// Copyright IBM Corp. 2025 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/service/vpc"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func newStubVPCSession(t *testing.T, handler http.HandlerFunc) vpcClientStubSession {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	client, err := vpcv1.NewVpcV1(&vpcv1.VpcV1Options{
		URL:           srv.URL,
		Authenticator: &core.NoAuthAuthenticator{},
		Version:       core.StringPtr("2025-01-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	return vpcClientStubSession{client: client}
}

func writeJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(body))
}

// After import only the composite ID is in state. `action` is Optional+ForceNew with default "deliver", so if Read
// does not populate it the next plan shows `action: "" => "deliver" # forces replacement`.
func TestIbmIsVPCRoutingTableRouteReadSetsImportedArgs(t *testing.T) {
	meta := newStubVPCSession(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, `{"id":"route1","name":"r","destination":"10.0.0.0/24","action":"drop","advertise":true,`+
			`"next_hop":{"address":"0.0.0.0"},"origin":"user","zone":{"name":"us-south-1","href":"https://example.com/z"},`+
			`"href":"https://example.com/route1","lifecycle_state":"stable","created_at":"2026-01-01T00:00:00Z","priority":2}`)
	})
	res := vpc.ResourceIBMISVPCRoutingTableRoute()

	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
	d.SetId("vpc1/rt1/route1")
	if diags := res.ReadContext(context.Background(), d, meta); diags.HasError() {
		t.Fatalf("read failed: %v", diags)
	}
	for attr, want := range map[string]interface{}{
		"vpc": "vpc1", "routing_table": "rt1", "action": "drop", "advertise": true,
	} {
		if got := d.Get(attr); got != want {
			t.Errorf("%s = %v after read, want %v", attr, got, want)
		}
	}
}

func TestIbmIsVPCRoutingTableRouteReadMalformedID(t *testing.T) {
	meta := newStubVPCSession(t, func(w http.ResponseWriter, r *http.Request) { t.Error("API must not be called") })
	res := vpc.ResourceIBMISVPCRoutingTableRoute()
	for _, id := range []string{"abc", "vpc/rt", "vpc//route", "/rt/route", "a/b/c/d"} {
		d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
		d.SetId(id)
		if diags := res.ReadContext(context.Background(), d, meta); !diags.HasError() {
			t.Errorf("id %q: expected an error diagnostic", id)
		}
	}
}

func TestIbmIsVPNGatewayAdvertisedCidrReadMalformedID(t *testing.T) {
	meta := newStubVPCSession(t, func(w http.ResponseWriter, r *http.Request) { t.Error("API must not be called") })
	res := vpc.ResourceIBMISVPNGatewayAdvertisedCidr()
	for _, id := range []string{"gw/10.0.0.0", "gw"} {
		d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
		d.SetId(id)
		if diags := res.ReadContext(context.Background(), d, meta); !diags.HasError() {
			t.Errorf("id %q: expected an error diagnostic", id)
		}
	}
}

// The instance NIC floating IP resource must populate `floating_ip` on import (otherwise the plan shows an update that
// re-calls the add API) and must treat "<nic>" and "<instance>/<nic>" as the same network_interface.
func TestIbmIsInstanceNetworkInterfaceFloatingIPImportedArgs(t *testing.T) {
	meta := newStubVPCSession(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, `{"id":"fip1","name":"fip","address":"1.2.3.4","status":"available","crn":"crn:fip",`+
			`"href":"https://example.com/fip1","created_at":"2026-01-01T00:00:00Z","zone":{"name":"us-south-1","href":"https://example.com/z"}}`)
	})
	res := vpc.ResourceIBMIsInstanceNetworkInterfaceFloatingIp()

	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
	d.SetId("inst1/nic1/fip1")
	if diags := res.ReadContext(context.Background(), d, meta); diags.HasError() {
		t.Fatalf("read failed: %v", diags)
	}
	if got := d.Get("floating_ip").(string); got != "fip1" {
		t.Errorf("floating_ip = %q, want fip1", got)
	}

	suppress := res.Schema["network_interface"].DiffSuppressFunc
	if suppress == nil {
		t.Fatal("network_interface must have a DiffSuppressFunc")
	}
	for _, c := range []struct {
		old, new string
		want     bool
	}{
		{"nic1", "inst1/nic1", true},
		{"inst1/nic1", "nic1", true},
		{"nic1", "nic1", true},
		{"nic1", "inst1/nic2", false},
		{"nic1", "nic2", false},
		{"", "nic1", false},
	} {
		if got := suppress("network_interface", c.old, c.new, nil); got != c.want {
			t.Errorf("suppress(%q, %q) = %v, want %v", c.old, c.new, got, c.want)
		}
	}
}

// With allow_to_float, Read rewrites the ID to the server the attachment floated to. The ForceNew
// `bare_metal_server` argument must keep the configured value on refresh (only import, where it is empty, populates it).
func TestIbmIsBareMetalServerNetworkAttachmentReadParentAttr(t *testing.T) {
	meta := newStubVPCSession(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/network_attachments/") {
			writeJSON(w, `{"id":"nac1","name":"nac","interface_type":"pci","type":"primary","port_speed":1000,"allowed_vlans":[],`+
				`"href":"https://example.com/nac1","lifecycle_state":"stable","resource_type":"bare_metal_server_network_attachment",`+
				`"created_at":"2026-01-01T00:00:00Z","subnet":{"id":"sn1","href":"h","name":"sn","crn":"c","resource_type":"subnet"},`+
				`"primary_ip":{"id":"ip1","address":"10.0.0.4","href":"h","name":"ip","resource_type":"subnet_reserved_ip"},`+
				`"virtual_network_interface":{"id":"vni1","crn":"c","href":"h","name":"vni","resource_type":"virtual_network_interface"}}`)
			return
		}
		writeJSON(w, `{"id":"vni1","crn":"c","href":"h","name":"vni","resource_type":"virtual_network_interface","allow_ip_spoofing":false,`+
			`"auto_delete":false,"enable_infrastructure_nat":true,"protocol_state_filtering_mode":"auto","resource_group":{"id":"rg1"},`+
			`"primary_ip":{"id":"ip1","address":"10.0.0.4","href":"h","name":"ip","resource_type":"subnet_reserved_ip"},`+
			`"ips":[],"security_groups":[],"subnet":{"id":"sn1","href":"h","name":"sn","crn":"c","resource_type":"subnet"}}`)
	})
	res := vpc.ResourceIBMIsBareMetalServerNetworkAttachment()

	t.Run("import populates bare_metal_server", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
		d.SetId("bms1/nac1")
		if diags := res.ReadContext(context.Background(), d, meta); diags.HasError() {
			t.Fatalf("read failed: %v", diags)
		}
		if got := d.Get("bare_metal_server").(string); got != "bms1" {
			t.Fatalf("bare_metal_server = %q, want bms1", got)
		}
		if got := d.Get("virtual_network_interface_id").(string); got != "vni1" {
			t.Fatalf("virtual_network_interface_id = %q, want vni1", got)
		}
	})

	t.Run("configured bare_metal_server is not overwritten after the ID moves to another server", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"bare_metal_server": "bmsA"})
		d.SetId("bmsB/nac1") // ID as rewritten by Read after the attachment floated A -> B
		if diags := res.ReadContext(context.Background(), d, meta); diags.HasError() {
			t.Fatalf("read failed: %v", diags)
		}
		if got := d.Get("bare_metal_server").(string); got != "bmsA" {
			t.Fatalf("bare_metal_server = %q, want the configured bmsA", got)
		}
	})
}
