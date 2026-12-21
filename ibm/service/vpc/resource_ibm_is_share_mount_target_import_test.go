// Copyright IBM Corp. 2025 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/service/vpc"
	"github.com/IBM/go-sdk-core/v5/core"
	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type vpcClientStubSession struct {
	conns.ClientSession
	client *vpcv1.VpcV1
}

func (s vpcClientStubSession) VpcV1API() (*vpcv1.VpcV1, error) { return s.client, nil }

// TestIbmIsShareMountTargetReadSetsShareFromID is an offline regression test (no cloud account needed).
// After `terraform import` only the composite ID "<share_id>/<mount_target_id>" is in state.
// Read must populate the Required+ForceNew `share` argument from that ID; otherwise the next plan
// shows `+ share = "..." # forces replacement` and the imported mount target is destroyed and recreated.
func TestIbmIsShareMountTargetReadSetsShareFromID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"mt1","name":"target","href":"https://example.com/mt1","created_at":"2026-01-01T00:00:00Z",` +
			`"lifecycle_state":"stable","resource_type":"share_mount_target","access_control_mode":"security_group",` +
			`"transit_encryption":"none","mount_path":"10.0.0.1:/mnt","vpc":{"id":"vpc1","crn":"crn","href":"https://example.com/vpc1","name":"vpc"}}`))
	}))
	defer srv.Close()

	client, err := vpcv1.NewVpcV1(&vpcv1.VpcV1Options{
		URL:           srv.URL,
		Authenticator: &core.NoAuthAuthenticator{},
		Version:       core.StringPtr("2025-01-01"),
	})
	if err != nil {
		t.Fatal(err)
	}

	res := vpc.ResourceIBMIsShareMountTarget()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
	d.SetId("share1/mt1") // the only thing import puts in state

	if diags := res.ReadContext(context.Background(), d, vpcClientStubSession{client: client}); diags.HasError() {
		t.Fatalf("read failed: %v", diags)
	}
	if got := d.Get("share").(string); got != "share1" {
		t.Fatalf("share = %q after read, want %q", got, "share1")
	}
}

// Create of ibm_is_instance_network_interface_floating_ip accepts `network_interface` either as a plain NIC ID
// or as the composite "<instance_id>/<nic_id>" exposed by ibm_is_instance_network_interface.id.
// Read must populate the argument on import (empty state) but must not rewrite a configured composite value
// to the plain NIC ID, which would produce a diff on a ForceNew argument and replace the resource.
func TestIbmIsInstanceNetworkInterfaceFloatingIPReadParentAttrs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"fip1","name":"fip","address":"1.2.3.4","status":"available","crn":"crn:fip",` +
			`"href":"https://example.com/fip1","created_at":"2026-01-01T00:00:00Z","zone":{"name":"us-south-1","href":"https://example.com/z"}}`))
	}))
	defer srv.Close()

	client, err := vpcv1.NewVpcV1(&vpcv1.VpcV1Options{
		URL:           srv.URL,
		Authenticator: &core.NoAuthAuthenticator{},
		Version:       core.StringPtr("2025-01-01"),
	})
	if err != nil {
		t.Fatal(err)
	}
	res := vpc.ResourceIBMIsInstanceNetworkInterfaceFloatingIp()
	meta := vpcClientStubSession{client: client}

	t.Run("import populates parents", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{})
		d.SetId("inst1/nic1/fip1")
		if diags := res.ReadContext(context.Background(), d, meta); diags.HasError() {
			t.Fatalf("read failed: %v", diags)
		}
		if got := d.Get("instance").(string); got != "inst1" {
			t.Fatalf("instance = %q, want inst1", got)
		}
		if got := d.Get("network_interface").(string); got != "nic1" {
			t.Fatalf("network_interface = %q, want nic1", got)
		}
	})

	t.Run("configured composite network_interface is preserved", func(t *testing.T) {
		d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
			"instance":          "inst1",
			"network_interface": "inst1/nic1",
			"floating_ip":       "fip1",
		})
		d.SetId("inst1/nic1/fip1")
		if diags := res.ReadContext(context.Background(), d, meta); diags.HasError() {
			t.Fatalf("read failed: %v", diags)
		}
		if got := d.Get("network_interface").(string); got != "inst1/nic1" {
			t.Fatalf("network_interface = %q, want the configured value inst1/nic1", got)
		}
	})
}
