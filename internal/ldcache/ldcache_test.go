/**
# SPDX-FileCopyrightText: Copyright (c) NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
**/

package ldcache

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/NVIDIA/nvidia-container-toolkit/internal/logger"
)

func buildCacheBytes(t *testing.T, nLibs uint32, entries []entry2, strTable []byte) []byte {
	t.Helper()

	var hdr header2
	copy(hdr.Magic[:], magicString2)
	copy(hdr.Version[:], magicVersion)
	hdr.NLibs = nLibs
	hdr.TableSize = uint32(len(strTable))

	var buf bytes.Buffer
	require.NoError(t, binary.Write(&buf, binary.LittleEndian, &hdr))
	for i := range entries {
		require.NoError(t, binary.Write(&buf, binary.LittleEndian, &entries[i]))
	}
	buf.Write(strTable)
	return buf.Bytes()
}

func TestParseRejectsOversizedNLibs(t *testing.T) {
	data := buildCacheBytes(t, math.MaxUint32, nil, nil)
	cache := &ldcache{
		data:   data,
		Reader: bytes.NewReader(data),
		logger: logger.New(),
	}

	err := cache.parse()
	require.ErrorIs(t, err, errInvalidCache)
}

func TestNewUnmapsOnParseError(t *testing.T) {
	root := t.TempDir()
	cachePath := filepath.Join(root, ldcachePath)
	require.NoError(t, os.MkdirAll(filepath.Dir(cachePath), 0o755))

	// Use an invalid magic string so parse() fails on both unpatched and patched
	// code, letting this test verify that the mapping is released on error.
	data := bytes.Repeat([]byte("X"), int(unsafe.Sizeof(header2{}))+16)
	require.NoError(t, os.WriteFile(cachePath, data, 0o600))

	cache, err := New(logger.New(), root)
	require.ErrorIs(t, err, errInvalidCache)
	require.Nil(t, cache)

	maps, err := os.ReadFile("/proc/self/maps")
	require.NoError(t, err)
	require.False(t, strings.Contains(string(maps), cachePath), "expected %s to be unmapped on parse error", cachePath)
}

func TestNewValidCache(t *testing.T) {
	root := t.TempDir()
	cachePath := filepath.Join(root, ldcachePath)
	require.NoError(t, os.MkdirAll(filepath.Dir(cachePath), 0o755))

	const (
		libKey = "libcuda.so.1"
		libVal = "/usr/lib/x86_64-linux-gnu/libcuda.so.1"
	)
	var hdr header2
	entriesSize := int(unsafe.Sizeof(entry2{}))
	baseOffset := uint32(unsafe.Sizeof(hdr)) + uint32(entriesSize)
	strTable := append([]byte(libKey+"\x00"), []byte(libVal+"\x00")...)

	entries := []entry2{
		{
			Flags: flagTypeELF | flagArchX8664,
			Key:   baseOffset,
			Value: baseOffset + uint32(len(libKey)+1),
		},
	}

	data := buildCacheBytes(t, 1, entries, strTable)
	require.NoError(t, os.WriteFile(cachePath, data, 0o600))

	cache, err := New(logger.New(), root)
	require.NoError(t, err)
	require.NotNil(t, cache)
	t.Cleanup(func() {
		_ = cache.(*ldcache).Close()
	})

	libs32, libs64 := cache.List()
	require.Empty(t, libs32)
	require.Equal(t, []string{filepath.Join(root, libVal)}, libs64)
}
