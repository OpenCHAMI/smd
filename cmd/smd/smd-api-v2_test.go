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
		name:          "absent serial console remains nil",
		serialConsole: ``,
		expected:      nil,
	}, {
		name:          "empty serial console object remains nil",
		serialConsole: `, "serial_console": {}`,
		expected:      nil,
	}, {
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
	}, {
		name:          "ipmi takes precedence over impi",
		serialConsole: `, "serial_console": {"ipmi": {"enabled": true, "port": 623}, "impi": {"enabled": false, "port": 999}}`,
		expected: &rf.SerialConsole{
			IPMI: &rf.SerialConsoleProtocol{ServiceEnabled: true, Port: 623},
		},
	}, {
		name:          "telnet protocol",
		serialConsole: `, "serial_console": {"telnet": {"enabled": true, "port": 23}}`,
		expected: &rf.SerialConsole{
			Telnet: &rf.SerialConsoleProtocol{ServiceEnabled: true, Port: 23},
		},
	}}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			payload := `{"ID": "x7000c0s35b0", "FQDN": "10.41.0.41", "SchemaVersion": 1,
			  "Systems": [{"uri": "/redfish/v1/Systems/System.Embedded.1", "uuid": "u1"` + test.serialConsole + `}]}`
			results.InsertComponent.Return.err = nil
			results.UpsertCompEndpoint.Return.err = nil
			results.UpsertCompEndpoint.Input.cep = nil
			if err := s.parseRedfishEndpointDataV2(httptest.NewRecorder(), []byte(payload), false); err != nil {
				t.Fatal(err)
			}
			if results.UpsertCompEndpoint.Input.cep == nil {
				t.Fatal("expected UpsertCompEndpoint to be called")
			}
			got := results.UpsertCompEndpoint.Input.cep.RedfishSystemInfo.SerialConsole
			if !reflect.DeepEqual(test.expected, got) {
				t.Errorf("expected %+v, got %+v", test.expected, got)
			}
		})
	}
}

func TestParseRedfishEndpointDataV2Managers(t *testing.T) {
	tests := []struct {
		name          string
		payload       string
		expectedOdata string
		expectedShell []rf.CommandConnectType
	}{{
		name: "sole empty manager is kept",
		payload: `{"ID": "x7000c0s35b0", "FQDN": "10.41.0.41", "SchemaVersion": 1,
		  "Managers": [
		    {"uri": "/redfish/v1/Managers/iDRAC.Embedded.1", "actions": ["GracefulRestart"]}]}`,
		expectedOdata: "/redfish/v1/Managers/iDRAC.Embedded.1",
		expectedShell: []rf.CommandConnectType{},
	}, {
		name: "primary manager wins over trailing empty auxiliary manager",
		payload: `{"ID": "x7000c0s35b0", "FQDN": "10.41.0.41", "MACAddr": "b4:e9:b8:ff:f5:52", "SchemaVersion": 1,
		  "Managers": [
		    {"uri": "/redfish/v1/Managers/iDRAC.Embedded.1", "command_shell": ["SSH"],
		     "ethernet_interfaces": [{"mac": "b4:e9:b8:ff:f5:52", "ip": "10.41.0.41"}]},
		    {"uri": "/redfish/v1/Managers/HGX_BMC_0", "command_shell": []}]}`,
		expectedOdata: "/redfish/v1/Managers/iDRAC.Embedded.1",
		expectedShell: []rf.CommandConnectType{rf.CommandConnectSSH},
	}, {
		name: "primary manager wins via MAC/FQDN over trailing auxiliary manager with internal usb0",
		payload: `{"ID": "x7000c0s35b0", "FQDN": "10.41.0.41", "MACAddr": "b4:e9:b8:ff:f5:52", "SchemaVersion": 1,
		  "Managers": [
		    {"uri": "/redfish/v1/Managers/iDRAC.Embedded.1", "command_shell": ["SSH"],
		     "ethernet_interfaces": [{"mac": "B4:E9:B8:FF:F5:52", "ip": "10.41.0.41"}]},
		    {"uri": "/redfish/v1/Managers/HGX_BMC_0", "command_shell": [],
		     "ethernet_interfaces": [{"uri": "/redfish/v1/Managers/HGX_BMC_0/EthernetInterfaces/usb0", "mac": "aa:bb:cc:dd:ee:ff", "ip": "172.31.13.251"}]}]}`,
		expectedOdata: "/redfish/v1/Managers/iDRAC.Embedded.1",
		expectedShell: []rf.CommandConnectType{rf.CommandConnectSSH},
	}, {
		name: "system links.managers disambiguates without MAC or FQDN match",
		payload: `{"ID": "x7000c0s35b0", "FQDN": "10.41.0.41", "SchemaVersion": 1,
		  "Managers": [
		    {"uri": "https://10.41.0.41/redfish/v1/Managers/HGX_BMC_0", "command_shell": ["SSH"]},
		    {"uri": "https://10.41.0.41/redfish/v1/Managers/iDRAC.Embedded.1", "command_shell": ["SSH", "IPMI"]}],
		  "Systems": [
		    {"uri": "/redfish/v1/Systems/System.Embedded.1", "uuid": "u1",
		     "links": {"managers": ["/redfish/v1/Managers/iDRAC.Embedded.1"]}}]}`,
		expectedOdata: "/redfish/v1/Managers/iDRAC.Embedded.1",
		expectedShell: []rf.CommandConnectType{rf.CommandConnectSSH, rf.CommandConnectIPMI},
	}}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			results.InsertComponent.Return.err = nil
			results.InsertCompEthInterface.Return.err = nil
			results.UpsertCompEndpoints.Return.err = nil
			results.UpsertCompEndpoint.Return.err = nil
			results.UpsertCompEndpoints.Input.ceps = nil
			if err := s.parseRedfishEndpointDataV2(httptest.NewRecorder(), []byte(test.payload), false); err != nil {
				t.Fatal(err)
			}
			if results.UpsertCompEndpoints.Input.ceps == nil || len(results.UpsertCompEndpoints.Input.ceps.ComponentEndpoints) == 0 {
				t.Fatal("expected BMC ComponentEndpoint to be upserted")
			}
			bmc := results.UpsertCompEndpoints.Input.ceps.ComponentEndpoints[0]
			if bmc.OdataID != test.expectedOdata {
				t.Errorf("expected manager %s, got %s", test.expectedOdata, bmc.OdataID)
			}
			if cs := bmc.RedfishManagerInfo.CommandShell; cs == nil || !reflect.DeepEqual(test.expectedShell, cs.ConnectTypesSupported) {
				t.Errorf("expected CommandShell with %v, got %+v", test.expectedShell, cs)
			}
		})
	}
}

func TestParseRedfishEndpointDataV2IPoIBEthernetInterface(t *testing.T) {
	payload := `{"ID": "x804c4s1b61", "FQDN": "x804c4s1b61", "SchemaVersion": 1,
	  "Systems": [{"uri": "/redfish/v1/Systems/1", "uuid": "65b7316a-2076-497b-8400-41e982f21fce",
	    "ethernet_interfaces": [
	      {"name": "ibp22s0", "description": "ibp22s0",
	       "mac": "20:00:10:86:FE:80:00:00:00:00:00:00:a0:88:c2:03:00:04:e0:f0",
	       "ip": "10.22.124.13"}]}]}`
	results.InsertComponent.Return.err = nil
	results.InsertCompEthInterface.Return.err = nil
	results.InsertCompEthInterface.Input.cei = nil
	results.UpsertCompEndpoint.Return.err = nil
	w := httptest.NewRecorder()
	if err := s.parseRedfishEndpointDataV2(w, []byte(payload), false); err != nil {
		t.Fatal(err)
	}
	if w.Body.Len() != 0 {
		t.Errorf("unexpected error response: %s", w.Body.String())
	}
	cei := results.InsertCompEthInterface.Input.cei
	if cei == nil {
		t.Fatal("expected InsertCompEthInterface to be called")
	}
	if want := "20001086fe80000000000000a088c2030004e0f0"; cei.ID != want {
		t.Errorf("expected ID %s, got %s", want, cei.ID)
	}
	if want := "20:00:10:86:fe:80:00:00:00:00:00:00:a0:88:c2:03:00:04:e0:f0"; cei.MACAddr != want {
		t.Errorf("expected MACAddr %s, got %s", want, cei.MACAddr)
	}
	if want := "x804c4s1b61n0"; cei.CompID != want {
		t.Errorf("expected CompID %s, got %s", want, cei.CompID)
	}
}
