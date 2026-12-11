package client

import (
	"crypto/tls"
	"net"
	"testing"

	"github.com/emanueldias01/gotunnel/internal/common"
	"github.com/hashicorp/yamux"
)

func TestConnectServerUsesTLS(t *testing.T) {
	tlsConfig, err := common.NewServerTLSConfig()
	if err != nil {
		t.Fatalf("create server TLS config: %v", err)
	}

	listener, err := tls.Listen("tcp", "127.0.0.1:0", tlsConfig)
	if err != nil {
		t.Fatalf("start TLS listener: %v", err)
	}
	defer listener.Close()

	serverDone := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverDone <- err
			return
		}

		session, err := yamux.Server(conn, nil)
		if err != nil {
			conn.Close()
			serverDone <- err
			return
		}
		defer session.Close()

		stream, err := session.Accept()
		if err == nil {
			stream.Close()
		}
		serverDone <- err
	}()

	host, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatalf("parse TLS listener address: %v", err)
	}

	session, err := ConnectServer(host, port)
	if err != nil {
		t.Fatalf("connect to TLS server: %v", err)
	}
	stream, err := session.Open()
	if err != nil {
		session.Close()
		t.Fatalf("open Yamux stream: %v", err)
	}
	stream.Close()
	session.Close()

	if err := <-serverDone; err != nil {
		t.Fatalf("accept TLS Yamux stream: %v", err)
	}
}
