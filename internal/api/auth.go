package api

import (
	"arthai/internal/auth"
	"net/url"
)

type Access struct {
	Auth       *auth.Manager
	PublicURL  string
	TrustProxy bool
}

func (s *Server) SetAccess(a Access) {
	s.access = a
	if u, err := url.Parse(a.PublicURL); err == nil && u.scheme == "https" {
		s.secure = true
		s.origin = u.Scheme + "://" + u.Host
	}
}
