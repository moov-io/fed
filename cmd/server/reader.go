// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/moov-io/base/log"
	"github.com/moov-io/fed"
	"github.com/moov-io/fed/pkg/download"
)

var (
	// These are the file names Fed looks for in INITIAL_DATA_DIRECTORY. The
	// order is the order of precedence. The first name that exists in the
	// directory is used, and the other names are ignored.
	fedachFilenames  = []string{"FedACHdir.txt", "fedachdir.json", "fedach.txt", "fedach.json"}
	fedwireFilenames = []string{"fpddir.txt", "fpddir.json", "fedwire.txt", "fedwire.json"}
)

func fedACHDataFile(logger log.Logger) (io.Reader, error) {
	initialDir := os.Getenv("INITIAL_DATA_DIRECTORY")
	file, err := inspectInitialDataDirectory(logger, initialDir, fedachFilenames)
	if err != nil {
		return nil, fmt.Errorf("inspecting %s for FedACH file failed: %w", initialDir, err)
	}
	if file != nil {
		logger.Info().Logf("found FedACH file in %s", initialDir)
		return file, nil
	}

	file, err = attemptFileDownload(logger, "fedach")
	if err != nil && !errors.Is(err, download.ErrMissingConfigValue) {
		return nil, fmt.Errorf("problem downloading fedach: %w", err)
	}

	if file != nil {
		logger.Info().Log("search: downloaded ACH file")
		return file, nil
	}

	path := readDataFilepath("FEDACH_DATA_PATH", "./data/FedACHdir.txt")
	logger.Logf("search: loading %s for ACH data", path)

	file, err = os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("problem opening %s: %w", path, err)
	}
	return file, nil
}

func fedWireDataFile(logger log.Logger) (io.Reader, error) {
	initialDir := os.Getenv("INITIAL_DATA_DIRECTORY")
	file, err := inspectInitialDataDirectory(logger, initialDir, fedwireFilenames)
	if err != nil {
		return nil, fmt.Errorf("inspecting %s for FedWire file failed: %w", initialDir, err)
	}
	if file != nil {
		logger.Info().Logf("found FedWire file in %s", initialDir)
		return file, nil
	}

	file, err = attemptFileDownload(logger, "fedwire")
	if err != nil && !errors.Is(err, download.ErrMissingConfigValue) {
		return nil, fmt.Errorf("problem downloading fedwire: %w", err)
	}

	if file != nil {
		logger.Info().Log("search: downloaded Wire file")
		return file, nil
	}

	path := readDataFilepath("FEDWIRE_DATA_PATH", "./data/fpddir.txt")
	logger.Logf("search: loading %s for Wire data", path)

	file, err = os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("problem opening %s: %w", path, err)
	}
	return file, nil
}

// inspectInitialDataDirectory looks in dir for one of the needles. The needles
// are in order of precedence: the first needle that matches a file in dir is
// used, no matter where that file is in the directory listing. A name with the
// exact case wins over a name that differs only in case. The path of the chosen
// file is logged, and so are the other matching files that are not used.
func inspectInitialDataDirectory(logger log.Logger, dir string, needles []string) (io.Reader, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("readdir on %s failed: %w", dir, err)
	}

	var matches []string // entry names in precedence order
	for _, needle := range needles {
		var exact, folded string
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			switch {
			case name == needle:
				exact = name
			case folded == "" && strings.EqualFold(name, needle):
				folded = name
			}
		}
		if exact != "" {
			matches = append(matches, exact)
		} else if folded != "" {
			matches = append(matches, folded)
		}
	}
	if len(matches) == 0 {
		return nil, nil
	}

	where := filepath.Join(dir, matches[0])
	if logger != nil {
		logger.Info().Logf("using %s from INITIAL_DATA_DIRECTORY", where)
		for _, other := range matches[1:] {
			logger.Warn().Logf("ignoring %s in INITIAL_DATA_DIRECTORY; %s has a higher precedence", filepath.Join(dir, other), matches[0])
		}
	}

	fd, err := os.Open(where)
	if err != nil {
		return nil, fmt.Errorf("opening %s failed: %w", where, err)
	}
	return fd, nil
}

// sourceName returns the file path of r when r is an open file, and an empty
// string for other readers such as a downloaded directory.
func sourceName(r io.Reader) string {
	if f, ok := r.(*os.File); ok {
		return f.Name()
	}
	return ""
}

// validateFRBConfig returns an error when only one of FRB_ROUTING_NUMBER and
// FRB_DOWNLOAD_CODE is set. A download needs both values, and without this check
// the server would silently use the bundled files.
func validateFRBConfig() error {
	routingNumber, downloadCode := os.Getenv("FRB_ROUTING_NUMBER"), os.Getenv("FRB_DOWNLOAD_CODE")
	if (routingNumber == "") != (downloadCode == "") {
		return errors.New("FRB_ROUTING_NUMBER and FRB_DOWNLOAD_CODE must both be set, or both be empty")
	}
	return nil
}

func attemptFileDownload(logger log.Logger, listName string) (io.Reader, error) {
	if err := validateFRBConfig(); err != nil {
		return nil, err
	}

	client, err := download.NewClient(&download.ClientOpts{
		Logf: func(format string, args ...interface{}) {
			logger.Info().Logf(format, args...)
		},
	})
	if err != nil {
		return nil, fmt.Errorf("client setup: %w", err)
	}
	logger.Logf("download: attempting %s", listName)
	return client.GetList(listName)
}

func readDataFilepath(env, fallback string) string {
	if v := os.Getenv(env); v != "" {
		return v
	}
	return fallback
}

// readFEDACHData opens and reads FedACHdir.txt then runs ACHDictionary.Read() to
// parse and define ACHDictionary properties
func (s *searcher) readFEDACHData(reader io.Reader) error {
	if s.logger != nil {
		s.logger.Logf("Read of FED ACH data from %T", reader)
	}

	if closer, ok := reader.(io.Closer); ok {
		defer closer.Close()
	}

	s.achSource = sourceName(reader)
	s.ACHDictionary = fed.NewACHDictionary()
	if err := s.ACHDictionary.Read(reader); err != nil {
		return fmt.Errorf("ERROR: reading FedACHdir.txt %v", err)
	}

	recordCount := len(s.ACHDictionary.ACHParticipants)
	if recordCount <= 0 {
		return errors.New("read zero records from FedACH file")
	} else {
		if s.logger != nil {
			s.logger.With(log.Fields{
				"records": log.Int(recordCount),
			}).Logf("Finished refresh of ACH data")
		}
	}

	return nil
}

// readFEDWIREData opens and reads fpddir.txt then runs WIREDictionary.Read() to
// parse and define WIREDictionary properties
func (s *searcher) readFEDWIREData(reader io.Reader) error {
	if s.logger != nil {
		s.logger.Logf("Read of FED Wire data from %T", reader)
	}

	if closer, ok := reader.(io.Closer); ok {
		defer closer.Close()
	}

	s.wireSource = sourceName(reader)
	s.WIREDictionary = fed.NewWIREDictionary()
	if err := s.WIREDictionary.Read(reader); err != nil {
		return fmt.Errorf("ERROR: reading fpddir.txt %v", err)
	}

	recordCount := len(s.WIREDictionary.WIREParticipants)
	if recordCount <= 0 {
		return errors.New("read zero records from FedWire file")
	} else {
		if s.logger != nil {
			s.logger.With(log.Fields{
				"records": log.Int(recordCount),
			}).Logf("Finished refresh of WIRE data")
		}
	}

	return nil
}
