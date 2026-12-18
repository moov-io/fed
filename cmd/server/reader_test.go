// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/moov-io/base/log"

	"github.com/stretchr/testify/require"
)

func TestReader__fedACHDataFile(t *testing.T) {
	t.Setenv("FRB_ROUTING_NUMBER", "")
	t.Setenv("FRB_DOWNLOAD_CODE", "")

	r, err := fedACHDataFile(log.NewTestLogger())
	require.Nil(t, r)
	require.ErrorContains(t, err, "no such file or directory")
}

func TestReader__fedWireDataFile(t *testing.T) {
	t.Setenv("FRB_ROUTING_NUMBER", "")
	t.Setenv("FRB_DOWNLOAD_CODE", "")

	r, err := fedWireDataFile(log.NewTestLogger())
	require.Nil(t, r)
	require.ErrorContains(t, err, "no such file or directory")
}

func TestReader_inspectInitialDataDirectory(t *testing.T) {
	logger := log.NewNopLogger()

	dir := t.TempDir()

	err := os.WriteFile(filepath.Join(dir, "fedach.txt"), nil, 0600)
	require.NoError(t, err)
	err = os.WriteFile(filepath.Join(dir, "fedwire.txt"), nil, 0600)
	require.NoError(t, err)

	// FedACH files
	fd, err := inspectInitialDataDirectory(logger, dir, fedachFilenames)
	require.NoError(t, err)

	file, ok := fd.(*os.File)
	require.True(t, ok)
	require.Equal(t, filepath.Join(dir, "fedach.txt"), file.Name())

	// FedWire files
	fd, err = inspectInitialDataDirectory(logger, dir, fedwireFilenames)
	require.NoError(t, err)

	file, ok = fd.(*os.File)
	require.True(t, ok)
	require.Equal(t, filepath.Join(dir, "fedwire.txt"), file.Name())
}

// caseSensitiveFS returns true when dir can hold two files with names that differ only in case.
// The default file systems on macOS and Windows cannot.
func caseSensitiveFS(t *testing.T, dir string) bool {
	t.Helper()

	probe := filepath.Join(dir, "case-probe")
	require.NoError(t, os.Mkdir(probe, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(probe, "a"), nil, 0600))
	require.NoError(t, os.WriteFile(filepath.Join(probe, "A"), nil, 0600))

	entries, err := os.ReadDir(probe)
	require.NoError(t, err)
	return len(entries) == 2
}

func TestReader_inspectInitialDataDirectoryPrecedence(t *testing.T) {
	touch := func(t *testing.T, dir string, names ...string) {
		t.Helper()
		for _, name := range names {
			require.NoError(t, os.WriteFile(filepath.Join(dir, name), nil, 0600))
		}
	}

	cases := []struct {
		desc    string
		files   []string
		needles []string
		want    string
		ignored []string

		// needsCaseSensitiveFS skips a case that writes two names that differ only in case.
		needsCaseSensitiveFS bool
	}{
		{
			desc:    "ACH txt beats json",
			files:   []string{"fedachdir.json", "FedACHdir.txt"},
			needles: fedachFilenames,
			want:    "FedACHdir.txt",
			ignored: []string{"fedachdir.json"},
		},
		{
			desc:    "Wire txt beats json",
			files:   []string{"fpddir.json", "fpddir.txt"},
			needles: fedwireFilenames,
			want:    "fpddir.txt",
			ignored: []string{"fpddir.json"},
		},
		{
			desc:    "ACH name order follows the list, not the directory order",
			files:   []string{"fedach.json", "fedach.txt", "fedachdir.json"},
			needles: fedachFilenames,
			want:    "fedachdir.json",
			ignored: []string{"fedach.txt", "fedach.json"},
		},
		{
			desc:    "Wire name order follows the list, not the directory order",
			files:   []string{"fedwire.json", "fedwire.txt"},
			needles: fedwireFilenames,
			want:    "fedwire.txt",
			ignored: []string{"fedwire.json"},
		},
		{
			desc:    "a name that differs only in case is accepted",
			files:   []string{"FEDACH.TXT"},
			needles: fedachFilenames,
			want:    "FEDACH.TXT",
		},
		{
			desc:    "the exact case wins over a different case",
			files:   []string{"FEDACHDIR.TXT", "FedACHdir.txt"},
			needles: fedachFilenames,
			want:    "FedACHdir.txt",

			needsCaseSensitiveFS: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.desc, func(t *testing.T) {
			dir := t.TempDir()
			if tc.needsCaseSensitiveFS && !caseSensitiveFS(t, dir) {
				t.Skip("the file system ignores the case of file names")
			}
			touch(t, dir, tc.files...)

			buf, logger := log.NewBufferLogger()
			fd, err := inspectInitialDataDirectory(logger, dir, tc.needles)
			require.NoError(t, err)

			file, ok := fd.(*os.File)
			require.True(t, ok)
			defer file.Close()
			require.Equal(t, filepath.Join(dir, tc.want), file.Name())

			require.Contains(t, buf.String(), "using "+filepath.Join(dir, tc.want))
			for _, name := range tc.ignored {
				require.Contains(t, buf.String(), "ignoring "+filepath.Join(dir, name))
			}
		})
	}

	t.Run("no match", func(t *testing.T) {
		dir := t.TempDir()
		touch(t, dir, "other.txt")
		require.NoError(t, os.Mkdir(filepath.Join(dir, "fedach.txt"), 0700)) // a directory is not a data file

		fd, err := inspectInitialDataDirectory(log.NewNopLogger(), dir, fedachFilenames)
		require.NoError(t, err)
		require.Nil(t, fd)
	})
}

// The repository data directory has the real files and small json samples.
func TestReader_inspectInitialDataDirectoryRepoData(t *testing.T) {
	dir := filepath.Join("..", "..", "data")

	fd, err := inspectInitialDataDirectory(log.NewNopLogger(), dir, fedachFilenames)
	require.NoError(t, err)
	require.Equal(t, filepath.Join(dir, "FedACHdir.txt"), sourceName(fd))
	fd.(*os.File).Close()

	fd, err = inspectInitialDataDirectory(log.NewNopLogger(), dir, fedwireFilenames)
	require.NoError(t, err)
	require.Equal(t, filepath.Join(dir, "fpddir.txt"), sourceName(fd))
	fd.(*os.File).Close()
}

func TestReader__partialFRBConfig(t *testing.T) {
	t.Setenv("INITIAL_DATA_DIRECTORY", "")
	t.Setenv("FEDACH_DATA_PATH", filepath.Join("..", "..", "data", "FedACHdir.txt"))
	t.Setenv("FEDWIRE_DATA_PATH", filepath.Join("..", "..", "data", "fpddir.txt"))

	for _, env := range []map[string]string{
		{"FRB_ROUTING_NUMBER": "123456780", "FRB_DOWNLOAD_CODE": ""},
		{"FRB_ROUTING_NUMBER": "", "FRB_DOWNLOAD_CODE": "code"},
	} {
		for k, v := range env {
			t.Setenv(k, v)
		}

		r, err := fedACHDataFile(log.NewNopLogger())
		require.Nil(t, r)
		require.ErrorContains(t, err, "FRB_ROUTING_NUMBER and FRB_DOWNLOAD_CODE must both be set")

		r, err = fedWireDataFile(log.NewNopLogger())
		require.Nil(t, r)
		require.ErrorContains(t, err, "FRB_ROUTING_NUMBER and FRB_DOWNLOAD_CODE must both be set")
	}

	// Neither value set uses the data paths
	t.Setenv("FRB_ROUTING_NUMBER", "")
	t.Setenv("FRB_DOWNLOAD_CODE", "")

	r, err := fedACHDataFile(log.NewNopLogger())
	require.NoError(t, err)
	require.NotNil(t, r)
	r.(*os.File).Close()
}

func TestReader__validateFRBConfig(t *testing.T) {
	cases := []struct {
		routing, code string
		wantErr       bool
	}{
		{"", "", false},
		{"123456780", "code", false},
		{"123456780", "", true},
		{"", "code", true},
	}
	for _, tc := range cases {
		t.Setenv("FRB_ROUTING_NUMBER", tc.routing)
		t.Setenv("FRB_DOWNLOAD_CODE", tc.code)

		err := validateFRBConfig()
		if tc.wantErr {
			require.ErrorContains(t, err, "must both be set, or both be empty")
		} else {
			require.NoError(t, err)
		}
	}
}

func TestReader__warnIfDataStalePath(t *testing.T) {
	s := &searcher{logger: log.NewNopLogger()}

	achPath := filepath.Join("..", "..", "data", "FedACHdir.txt")
	wirePath := filepath.Join("..", "..", "data", "fpddir.txt")
	achFile, err := os.Open(achPath)
	require.NoError(t, err)
	wireFile, err := os.Open(wirePath)
	require.NoError(t, err)

	buf, logger := log.NewBufferLogger()
	require.NoError(t, setupSearcher(logger, s, achFile, wireFile))

	require.Contains(t, buf.String(), "FedACH data is stale: latest record date is 2018-12-04; replace "+achPath+" with a current directory file")
	require.Contains(t, buf.String(), "Fedwire data is stale: latest record date is 2018-12-03; replace "+wirePath+" with a current directory file")

	// Data that is not from a file has no path to print
	s = &searcher{achStats: ListStats{Latest: time.Now().AddDate(-3, 0, 0)}}
	buf, logger = log.NewBufferLogger()
	s.warnIfDataStale(logger)
	require.Contains(t, buf.String(), "FedACH data is stale: latest record date is")
	require.Contains(t, buf.String(), "check the FRB download")
	require.NotContains(t, buf.String(), "data/FedACHdir.txt")
}

func TestReader__readFEDACHData(t *testing.T) {
	s := &searcher{logger: log.NewNopLogger()}

	achFile, err := os.Open(filepath.Join("..", "..", "data", "FedACHdir.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.readFEDACHData(achFile); err != nil {
		t.Fatal(err)
	}
	if len(s.ACHDictionary.ACHParticipants) == 0 {
		t.Error("no ACH entries parsed")
	}

	// bad path
	achFile, err = os.Open("reader_test.go") // invalid fedach file
	if err != nil {
		t.Fatal(err)
	}
	defer achFile.Close()
	if err := s.readFEDACHData(achFile); err == nil {
		t.Error("expected error")
	}
}

func TestReader__readFEDWIREData(t *testing.T) {
	s := &searcher{logger: log.NewNopLogger()}

	wireFile, err := os.Open(filepath.Join("..", "..", "data", "fpddir.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.readFEDWIREData(wireFile); err != nil {
		t.Fatal(err)
	}
	if len(s.WIREDictionary.WIREParticipants) == 0 {
		t.Error("no Wire entries parsed")
	}

	// bad path
	wireFile, err = os.Open("reader_test.go")
	if err != nil {
		t.Fatal(err)
	}
	defer wireFile.Close()
	if err := s.readFEDWIREData(wireFile); err == nil {
		t.Error("expected error")
	}
}

func TestReader__readDataFilepath(t *testing.T) {
	if v := readDataFilepath("MISSING", "value"); v != "value" {
		t.Errorf("got %q", v)
	}
	if v := readDataFilepath("PATH", "value"); v == "" || v == "value" {
		t.Errorf("got %q", v)
	}
}
