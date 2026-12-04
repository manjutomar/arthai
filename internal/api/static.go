package api

type staticFiles struct {
	files map[string]*asset
}

type asset struct {
	body, gz []byte
	ctype    string
	etag     string
	immut    bool
}
