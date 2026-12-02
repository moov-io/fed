// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package fed

// Version is the version of fed. Release builds set it from the git tag with
//
//	-ldflags "-X github.com/moov-io/fed.Version=vX.Y.Z"
//
// The value is "dev" for builds that do not set it.
var Version = "dev"
