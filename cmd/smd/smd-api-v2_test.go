// MIT License
//
// Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC
//
// Permission is hereby granted, free of charge, to any person obtaining a
// copy of this software and associated documentation files (the "Software"),
// to deal in the Software without restriction, including without limitation
// the rights to use, copy, modify, merge, publish, distribute, sublicense,
// and/or sell copies of the Software, and to permit persons to whom the
// Software is furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included
// in all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL
// THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR
// OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE,
// ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR
// OTHER DEALINGS IN THE SOFTWARE.

package main

import (
	"net/http/httptest"
	"reflect"
	"testing"

	rf "github.com/openchami/smd/v2/pkg/redfish"
)

func TestParseRedfishEndpointDataV2SerialConsole(t *testing.T) {
	tests := []struct {
		name          string
		serialConsole string
		expected      *rf.SerialConsole
	}{{
		name:          "ssh with console entry command",
		serialConsole: `, "serial_console": {"ssh": {"enabled": true, "port": 22, "console_entry_command": "console com2"}}`,
		expected: &rf.SerialConsole{
			SSH: &rf.SerialConsoleProtocol{ServiceEnabled: true, Port: 22, ConsoleEntryCommand: "console com2"},
		},
	}, {
		name:          "magellan impi key is read as IPMI",
		serialConsole: `, "serial_console": {"impi": {"enabled": true, "port": 623}}`,
		expected: &rf.SerialConsole{
			IPMI: &rf.SerialConsoleProtocol{ServiceEnabled: true, Port: 623},
		},
	}}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			payload := `{"ID": "x7000c0s35b0", "FQDN": "10.41.0.41", "SchemaVersion": 1,
			  "Systems": [{"uri": "/redfish/v1/Systems/System.Embedded.1", "uuid": "u1"` + test.serialConsole + `}]}`
			results.InsertComponent.Return.err = nil
			results.UpsertCompEndpoint.Return.err = nil
			if err := s.parseRedfishEndpointDataV2(httptest.NewRecorder(), []byte(payload), false); err != nil {
				t.Fatal(err)
			}
			got := results.UpsertCompEndpoint.Input.cep.RedfishSystemInfo.SerialConsole
			if !reflect.DeepEqual(test.expected, got) {
				t.Errorf("expected %+v, got %+v", test.expected, got)
			}
		})
	}
}
