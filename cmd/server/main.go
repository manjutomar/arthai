
import (
	"log/slog"
	"net/http"
)

func main() {
	if err := run(); err != nil {
		slog.Error("failed to run server", "error", err)
		os.Exit(1)
	}
}

func run() error {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP network address")
	feedkind := flag.String("feed", "replay", "market data source: replay (recorded session), zerodha or upstox (live session)") 
	data := flag.String("data", "data", "data lake root")
	date := flag.String("date", "", "date of the replay session in YYYY-MM-DD format (default : latest imported date)"
	holidays := flag.String("holidays", "config/nse_holidays.csv", "path to holidays json file")
	watchlistpath := flag.String("watchlist", "config/watchlist.csv", "live: custom symbol list, used only when -universe has no files")
	universeDir := flag.String("universe", "config/universe", "live: index constituents list (nifty 50, midcap 100, smallcap 100), shown as a separate section")
	speed := flag.Float64("speed", 1, "replay: speed of the replay session (1 = real-time, 60 = one market hour per minute, 0 = max")
	startAt := flag.String("start", "", "replay: fast forward to this IST time ('HH:MM' pr 'now'); default session open")
	loop := flag.Bool("loop", true, "replay: restart when the session ends")
	paper := flag.Bool("paper", true, "enable simulate (paper) trading mode")
	paperCash := flag.Float64("paper-cash", 100000, "initial cash for paper trading mode")
	strategyGroups := flag.String("strategy-groups", "all", "Index sections the bot trades by default, comma-separated, eg. nifty 50,midcap 100,smallcap 100,all. Only used when -universe has no files")
	strategies := flag.String("strategies", "orb,vwap-reversal", "Strategies the bot can use (the first is on bydefault, toggle in the bot page): orb, vwap-reversal ('none' to disable all strategies)")
	recordDir := flag.String("record-dir", "", "where recordig go (default: <data>/recorded")
	logFormat := flag.String("log-format", "text", "text or json")
	publicURL := flag.String("public-url", "", `external address when hosted, e.g. https://arthaitrading.com (secure cookies, HSTS, trusts the local reverse proxy's X-Forwarded-For)`)
	loginFile := flag.String("login", "", "owner login file created by `go run ./cmd/auth` (default <data>/auth.json). Login is on whenever -public-url is set or the address is not localhost; on localhost it is off unless this flag is given")
	flag.Parse()
	publicBase = strings.TrimRight(*publicURL, "/")
	if err := envOverrides(); err != nil {
		return err
	}

	var hanlder slog.Handler = slog.NewTextHandler(os.Stderr, nil)
	if *logFormat == "json" {
		hanlder = slog.NewJSONHandler(os.Stderr, nil)
	}
	log := slog.New(hanlder)
	slog.SetDefault(log)

	hol, err := calendar.LoadHolidays(*holidays)
	if err != nil {
		return fmt.Errorf("failed to load holidays: %w", err)
	}
	cal := calendar.NewNSE(hol)
	indexBoard = indices.Open(filepath.Join(*data, "indices.json"))
	defer indexBoard.Flush()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var rec *recorder.Recorder
)