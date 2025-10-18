package sip

type RouteGroup struct {
	method      string
	middlewares []HandlerFunc
	s           *Server
}

type MessageReceive struct {
	CmdType string `xml:"CmdType"`
	SN      int    `xml:"SN"`
}

func newRouteGroup(method string, s *Server, ms ...HandlerFunc) *RouteGroup {
	return &RouteGroup{
		method:      method,
		middlewares: ms,
		s:           s,
	}
}

func (g *RouteGroup) addGroup(pattern string, handler ...HandlerFunc) {
	key := g.method + "-" + pattern
	g.s.addRoute(key, append(g.middlewares, handler...)...)
}

func (g *RouteGroup) Handle(pattern string, handler ...HandlerFunc) {
	g.addGroup(pattern, handler...)
}

type ClientRouteGroup struct {
	method      string
	middlewares []HandlerFunc
	c           *Client
}

func newClientRouteGroup(method string, c *Client, ms ...HandlerFunc) *ClientRouteGroup {
	return &ClientRouteGroup{
		method:      method,
		middlewares: ms,
		c:           c,
	}
}

func (g *ClientRouteGroup) addGroup(pattern string, handler ...HandlerFunc) {
	key := g.method + "-" + pattern
	g.c.addRoute(key, append(g.middlewares, handler...)...)
}

func (g *ClientRouteGroup) Handle(pattern string, handler ...HandlerFunc) {
	g.addGroup(pattern, handler...)
}
