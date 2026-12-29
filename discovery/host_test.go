// Copyright 2026-present Orbit Contributors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package discovery

import (
	"strings"
	"testing"
)

func TestNormalizeASCIIHostEnforcesDNSLengthAfterIDNAConversion(t *testing.T) {
	maximum := strings.Repeat("a", 253)
	if host, ok := normalizeASCIIHost(maximum); !ok || host != maximum {
		t.Fatalf("253-character ASCII hostname should be accepted: %q %v", host, ok)
	}
	if host, ok := normalizeASCIIHost(strings.Repeat("a", 254)); ok {
		t.Fatalf("254-character ASCII hostname should be rejected: %q", host)
	}
}
