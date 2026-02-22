package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
)

type Server interface {
	Address() string
	IsAlive() bool
	Serve(rw http.ResponseWriter, r *http.Request)
}

type simpleServer struct {
	addr  string
	proxy *httputil.ReverseProxy
}

type loadBalancer struct {
	port       string
	roundRobin int
	servers    []Server
}

func createSimpleServer(addr string) *simpleServer {
	surl, err := url.Parse(addr)
	handleError(err)
	return &simpleServer{
		addr:  addr,
		proxy: httputil.NewSingleHostReverseProxy(surl),
	}
}

func handleError(err error) {
	if err != nil {
		fmt.Println("Error while parsing the url: ", err.Error())
		os.Exit(1)
	}
}

func newLoadBalancer(port string, servers []Server) *loadBalancer {
	return &loadBalancer{
		port:       port,
		roundRobin: 0,
		servers:    servers,
	}
}

func (s *simpleServer) Address() string {
	return s.addr
}

func (s *simpleServer) IsAlive() bool {
	return true
}

func (s *simpleServer) Serve(rw http.ResponseWriter, req *http.Request) {
	s.proxy.ServeHTTP(rw, req)
}

func (lb *loadBalancer) getNextAvailableServer() Server {
	server_available := lb.servers[lb.roundRobin%len(lb.servers)]
	for !server_available.IsAlive() {
		lb.roundRobin++
		server_available = lb.servers[lb.roundRobin%len(lb.servers)]
	}
	lb.roundRobin++
	return server_available
}

func (lb *loadBalancer) serveProxy(rw http.ResponseWriter, req *http.Request) {
	targetServer := lb.getNextAvailableServer()
	fmt.Printf("Forwarding the request to address %s\n", targetServer.Address())
	targetServer.Serve(rw, req)
}

func main() {
	servers := []Server{
		createSimpleServer("https://leetcode.com"),
		createSimpleServer("https://www.codechef.com/dashboard"),
		createSimpleServer("https://codeforces.com/contests"),
	}

	lb := newLoadBalancer("8040", servers)
	handleRedirect := func(rw http.ResponseWriter, req *http.Request) {
		lb.serveProxy(rw, req)
	}

	http.HandleFunc("/", handleRedirect)
	fmt.Printf("Serving requests at localhost %s\n", lb.port)

	http.ListenAndServe(":"+lb.port, nil)
}
