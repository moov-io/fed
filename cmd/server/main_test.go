// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package main

import (
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/moov-io/base/log"

	"github.com/stretchr/testify/require"
)

func TestSearcher__setup(t *testing.T) {
	s := &searcher{logger: log.NewNopLogger()}

	logger := log.NewNopLogger()
	achFile, err := os.Open(filepath.Join("..", "..", "data", "FedACHdir.txt"))
	if err != nil {
		t.Fatal(err)
	}
	wireFile, err := os.Open(filepath.Join("..", "..", "data", "fpddir.txt"))
	if err != nil {
		t.Fatal(err)
	}

	if err := setupSearcher(logger, s, achFile, wireFile); err != nil {
		t.Fatal(err)
	}
	if err := setupSearcher(logger, s, achFile, nil); err == nil {
		t.Errorf("expected error")
	}
	if err := setupSearcher(logger, s, nil, nil); err == nil {
		t.Errorf("expected error")
	}
}

func TestListenAndServe__addressInUse(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()

	// The address is taken, so the server must return an error
	serve := &http.Server{Addr: ln.Addr().String()}
	err = listenAndServe(log.NewNopLogger(), serve, "", "")
	require.ErrorContains(t, err, "address already in use")
}

func TestListenAndServe__shutdown(t *testing.T) {
	serve := &http.Server{Addr: "127.0.0.1:0"}
	require.NoError(t, serve.Shutdown(t.Context()))

	// A server that was shut down is not an error
	require.NoError(t, listenAndServe(log.NewNopLogger(), serve, "", ""))
}
