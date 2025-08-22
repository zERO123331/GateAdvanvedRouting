package server

import "net"

type Server struct {
	name string
	addr net.Addr
}

func (r *Server) Name() string {
	return r.name
}

func (r *Server) Addr() net.Addr {
	return r.addr
}

func (r *Server) SetName(name string) {
	r.name = name
}

func (r *Server) SetAddr(addr net.Addr) {
	r.addr = addr
}
