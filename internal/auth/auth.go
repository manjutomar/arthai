package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"
)

// Credentials is the owner's login, as stored on disk.
type Credentials struct {
	Version      string    `json:"version"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"passwordHash"`
	TOTPSecret   string    `json:"totpsecret"` // base32, no padding
	Created      time.Time `json:"created"`
}

const (
	argon2Time    uint32 = 3
	argon2Memory  uint32 = 64 * 1024
	argon2Threads uint8  = 1
	argon2KeyLen  uint32 = 32
)

func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, argon2Time, argon2Memory, argon2Threads, argon2KeyLen)
	return fmt.Sprintf("argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", argon2Memory, argon2Time, argon2Threads, base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

// CheckPassword checks if the provided password matches the encoded hash.
func CheckPassword(encoded, pw string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 5 || parts[0] != "argon2id" || parts[1] != "v=19" {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[2], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil || m == 0 || t == 0 || p == 0 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[3])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[4])
	if err1 != nil || err2 != nil || len(want) == 0 {
		return false
	}
	got := argon2.IDKey([]byte(pw), salt, t, m, p, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

func NewToTPSecret() (string, error) {
	// Generate a random 20-byte secret
	secret := make([]byte, 20)
	if _, err := rand.Read(secret); err != nil {
		return "", err
	}

	// Encode the secret in base32 without padding
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(secret), nil
}

// TOTPCOde generates a TOTP code for the given secret and time step.
func TOTPCOde(secret string, step int64) (string, error) {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(strings.TrimRight(secret, "=")))
	if err != nil {
		return "", err
	}

	// Convert step to byte array
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))
	h := hmac.New(sha1.New, key)
	h.Write(msg[:])
	sum := h.Sum(nil)
	off := sum[len(sum)-1] & 0x0F
	v := binary.BigEndian.Uint32(sum[off:]) & 0x7FFFFFFF
	return fmt.Sprintf("%06d", v%1000000), nil
}

func OTPAuthURI(issuer, user, secret string) string {
	return fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s&algorithm=SHA1&digits=6&period=30",
		pathEscape(issuer), pathEscape(user), secret, pathEscape(issuer))
}

func pathEscape(s string) string {
	return strings.ReplaceAll(s, " ", "%20")
}

func LoadCredentials(path string) (*Credentials, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil // No credentials file yet
	}
	if err != nil {
		return nil, err
	}
	if fi, err := os.Stat(path); err != nil && fi.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("%s is a readable by other users (mode %v): run chmod 600 %s", path, fi.Mode().Perm(), path)
	}
	var c Credentials
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", path, err)
	}
	if c.Username == "" || c.PasswordHash == "" || c.TOTPSecret == "" {
		return nil, fmt.Errorf("%s: incomplete credentials; re-run go run ./cmd/auth to set up", path)
	}
	return &c, nil
}

func SaveCredentials(path string, c *Credentials) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal credentials: %w", err)
	}
	return writeFile0600(path, b)
}

func writeFile0600(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("failed to create directory for %s: %w", path, err)
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("failed to open %s for writing: %w", tmp, err)
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return fmt.Errorf("failed to write %s: %w", tmp, err)
	}
	return os.Rename(tmp, path)
}

// ----- Manager: login, sessions, lockout -----

const (
	SessionTTL  = 7 * 24 * time.Hour
	IdleTimeout = 24 * time.Hour
	lockFor     = 15 * time.Minute
	maxFails    = 5
)

var ErrLocked = errors.New("too many failed login attempts; try again later")
var ErrBusy = errors.New("another login attempt is in progress; try again later")

const (
	MaxHashing = 10
	maxQueued  = 500
	maxWait    = 25 * time.Second
	maxPerIP   = 5
)

var ErrInvalid = errors.New("invalid username or password or code")

type session struct {
	User     string    `json:"user"`
	Created  time.Time `json:"created"`
	Expires  time.Time `json:"expires"`
	LastSeen time.Time `json:"lastseen"`
	IP       string    `json:"ip"`
	Agent    string    `json:"agent"`
}

type fails struct {
	first time.Time
	until time.Time
	count int
}

// Manager checks logins and holds sessions
type Manager struct {
	creds    *Credentials
	sessPath string
	now      func() time.Time

	mu       sync.Mutex
	sessions map[string]*session // sha256(token) hex -> session
	fails    map[string]*fails   // ip -> fails
	lastStep int64
	saved    time.Time
	inflight map[string]int // login attempts in progress, keyed by IP
	queued   int            // attempts waiting for hashing to finish

	slots chan struct{} // semaphore for hashing slots
	check func(encoded, pw string) bool
}

func NewManager(creds *Credentials, sessPath string) (*Manager, error) {
	m := &Manager{
		creds:    creds,
		sessPath: sessPath,
		now:      time.Now,
		sessions: make(map[string]*session),
		fails:    make(map[string]*fails),
		inflight: make(map[string]int),
		slots:    make(chan struct{}, MaxHashing),
		check:    CheckPassword,
	}
	b, err := os.ReadFile(sessPath)
	switch {
	case err == nil:
		if err := json.Unmarshal(b, &m.sessions); err != nil {
			m.sessions = make(map[string]*session) // corrupt file, start fresh
		}
	case !errors.Is(err, os.ErrNotExist):
		return nil, fmt.Errorf("failed to read %s: %w", sessPath, err)
	}
	m.mu.Lock()
	m.pruneLocked()
	m.mu.Unlock()
	return m, nil
}

func (m *Manager) Username() string {
	return m.creds.Username
}

func (m *Manager) Login(user, pw, code, ip, agent string) (string, error) {
	return m.LoginContext(context.Background(), user, pw, code, ip, agent)
}

func (m *Manager) LoginContext(ctx context.Context, user, pw, code, ip, agent string) (string, error) {
	now := m.now()
	m.mu.Lock()
	if f := m.fails[ip]; f != nil && now.Before(f.until) {
		m.mu.Unlock()
		return "", ErrLocked
	}
	if m.queued >= MaxHashing+maxQueued || m.inflight[ip] >= maxPerIP {
		m.mu.Unlock()
		return "", ErrBusy
	}
	m.queued++
	m.inflight[ip]++
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.queued--
		if m.inflight[ip]--; m.inflight[ip] <= 0 {
			delete(m.inflight, ip)
		}
		m.mu.Unlock()
	}()

	wait, cancel := context.WithTimeout(ctx, maxWait)
	defer cancel()
	select {
	case m.slots <- struct{}{}:
		// got a slot, proceed
	case <-wait.Done():
		return "", ErrBusy
	}

	pwOK := m.check(m.creds.PasswordHash, pw)
	<-m.slots // release slot
	userOK := subtle.ConstantTimeCompare([]byte(user), []byte(m.creds.Username)) == 1

	m.mu.Lock()
	defer m.mu.Unlock()
	steps, codeOK := m.checkCodeLocked(code, now)
	if !(pwOK && userOK && codeOK) {
		f := m.fails[ip]
		if f == nil || now.Sub(f.first) > lockFor {
			f = &fails{first: now}
			m.fails[ip] = f
		}
		f.count++
		if f.count >= maxFails {
			f.until = now.Add(lockFor)
			return "", ErrLocked
		}
		return "", ErrInvalid
	}
	// successful login, reset fails for this IP
	delete(m.fails, ip)
	m.lastStep = steps
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("failed to generate session token: %w", err)
	}
	tok := base64.RawURLEncoding.EncodeToString(raw)
	if len(agent) > 200 {
		agent = agent[:200]
	}
	m.sessions[hashToken(tok)] = &session{
		User:     m.creds.Username,
		Created:  now,
		Expires:  now.Add(SessionTTL),
		LastSeen: now,
		IP:       ip,
		Agent:    agent,
	}
	m.pruneLocked()
	return tok, m.saveLocked(now)
}

func (m *Manager) checkCodeLocked(code string, now time.Time) (int64, bool) {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return 0, false
	}
	if _, err := strconv.Atoi(code); err != nil {
		return 0, false
	}
	curr := now.Unix() / 30
	for _, s := range []int64{curr, curr - 1, curr + 1} {
		want, err := TOTPCOde(m.creds.TOTPSecret, s)
		if err == nil && subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 && s > m.lastStep {
			return s, true
		}
	}
	return 0, false
}

func (m *Manager) Check(token string) (string, bool) {
	if token == "" {
		return "", false
	}
	now := m.now()
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.sessions[hashToken(token)]
	if s == nil || now.After(s.Expires) {
		return "", false
	}
	if now.After(s.Expires) || now.Sub(s.LastSeen) > IdleTimeout {
		delete(m.sessions, hashToken(token))
		m.saveLocked()
		return "", false
	}
	s.LastSeen = now
	if now.Sub(m.saved) > 10*time.Minute {
		m.saveLocked(now)
	}
	return s.User, true
}

func (m *Manager) Logout(token string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sessions[hashToken(token)]; ok {
		delete(m.sessions, hashToken(token))
		m.saveLocked(m.now())
	}
}

func (m *Manager) pruneLocked() {
	now := m.now()
	for k, s := range m.sessions {
		if now.After(s.Expires) || now.Sub(s.LastSeen) > IdleTimeout {
			delete(m.sessions, k)
		}
	}
	for ip, f := range m.fails {
		if now.Sub(f.first) > lockFor && now.After(f.until) {
			delete(m.fails, ip)
		}
	}
}

func (m *Manager) saveLocked(now time.Time) error {
	m.saved = now
	b, err := json.Marshal(m.sessions)
	if err != nil {
		return fmt.Errorf("failed to marshal sessions: %w", err)
	}
	return writeFile0600(m.sessPath, b)
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}
