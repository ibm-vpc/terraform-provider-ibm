// Copyright IBM Corp. 2025 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc_test

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// testAccCheckImportedParentAttrsSet verifies that, after `terraform import`, the given
// Required+ForceNew parent attributes of a child resource are present in state.
// Child resources use a composite ID (<parent_id>/<child_id>). If Read does not set the
// parent attributes from that ID, they are missing from the imported state and the next plan
// shows `+ <parent> = "..." # forces replacement`.
func testAccCheckImportedParentAttrsSet(attrs ...string) resource.ImportStateCheckFunc {
	return func(states []*terraform.InstanceState) error {
		if len(states) != 1 {
			return fmt.Errorf("expected exactly 1 imported resource, got %d", len(states))
		}
		for _, attr := range attrs {
			if states[0].Attributes[attr] == "" {
				return fmt.Errorf("attribute %q was not set in state by import; "+
					"this forces replacement on the next plan", attr)
			}
		}
		return nil
	}
}
