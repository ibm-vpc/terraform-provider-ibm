---
layout: "ibm"
page_title: "IBM : ibm_is_public_address_range_authorized_cidrs"
description: |-
  Get information about PublicAddressRangeAuthorizedCIDRCollection
subcategory: "Virtual Private Cloud API"
---

# ibm_is_public_address_range_authorized_cidrs

Provides a read-only data source to retrieve information about a PublicAddressRangeAuthorizedCIDRCollection. You can then reference the fields of the data source in other resources within the same configuration by using interpolation syntax.

## Example Usage

```hcl
data "ibm_is_public_address_range_authorized_cidrs" "is_public_address_range_authorized_cidrs" {
	allocation_profile_family = "user"
	availability_mode = "regional"
}
```

## Argument Reference

You can specify the following arguments for this data source.

* `allocation_profile_family` - (Optional, String) Filters the collection to resources with an `allocation.profile_family` property matching the exact specified value.
  * Constraints: Allowable values are: `provider`, `user`. The value must match regular expression `/^[a-z][a-z0-9]*(_[a-z0-9]+)*$/`.
* `availability_mode` - (Optional, String) Filters the collection to resources with an `availability_mode` property matching the exact specified value.
  * Constraints: Allowable values are: `regional`, `zonal`. The value must match regular expression `/^[a-z][a-z0-9]*(_[a-z0-9]+)*$/`.
* `origin` - (Optional, String) Filters the collection to resources with an `origin` property matching the exact specified value.
  * Constraints: Allowable values are: `provider_migrated`, `provider_vpc`, `user_onboarded`. The value must match regular expression `/^[a-z][a-z0-9]*(_[a-z0-9]+)*$/`.

## Attribute Reference

After your data source is created, you can read values from the following attributes.

* `id` - The unique identifier of the PublicAddressRangeAuthorizedCIDRCollection.
* `authorized_cidrs` - (List) A page of public address range authorized CIDRs.
Nested schema for **authorized_cidrs**:
	* `allocation` - (List)
	Nested schema for **allocation**:
		* `count` - (Integer) The number of resources allocated from this public address range authorized CIDR.
		  * Constraints: The minimum value is `0`.
		* `profile_family` - (String) The profile `family` for resources allocated from this public address range authorized CIDR.- `provider`: The resources allocated from this authorized CIDR will have a profile  with a `family` value of `provider`.- `user`: The resources allocated from this authorized CIDR will have a profile with  a `family` value of `user`.The enumerated values for this property may[expand](https://cloud.ibm.com/apidocs/vpc#property-value-expansion) in the future.
		  * Constraints: Allowable values are: `provider`, `user`. The value must match regular expression `/^[a-z][a-z0-9]*(_[a-z0-9]+)*$/`.
	* `availability_mode` - (String) The availability mode of the public address range authorized CIDR:- `regional`: Resources allocated from the authorized CIDR can reside in any zone in the  region.- `zonal`: Resources allocated from the authorized CIDR must reside in the authorized  CIDR's `zone`.The enumerated values for this property may[expand](https://cloud.ibm.com/apidocs/vpc#property-value-expansion) in the future.
	  * Constraints: Allowable values are: `regional`, `zonal`. The value must match regular expression `/^[a-z][a-z0-9]*(_[a-z0-9]+)*$/`.
	* `cidr` - (String) The public IP address block for the public address range authorized CIDR, expressed in CIDR format.
	* `created_at` - (String) The date and time that the public address range authorized CIDR was created.
	* `crn` - (String) The CRN for this public address range authorized CIDR.
	* `href` - (String) The URL for this public address range authorized CIDR.
	  * Constraints: The maximum length is `8000` characters. The minimum length is `10` characters. The value must match regular expression `/^http(s)?:\/\/([^\/?#]*)([^?#]*)(\\?([^#]*))?(#(.*))?$/`.
	* `id` - (String) The unique identifier for this public address range authorized CIDR.
	  * Constraints: The maximum length is `64` characters. The minimum length is `1` character. The value must match regular expression `/^[-0-9a-z_]+$/`.
	* `ip_version` - (String) The IP version for this public address range authorized CIDR:- `ipv4`: An IPv4 public address range authorized CIDR.- `ipv6`: An IPv6 public address range authorized CIDR.The enumerated values for this property may[expand](https://cloud.ibm.com/apidocs/vpc#property-value-expansion) in the future.
	  * Constraints: Allowable values are: `ipv4`, `ipv6`. The value must match regular expression `/^[a-z][a-z0-9]*(_[a-z0-9]+)*$/`.
	* `lifecycle_reasons` - (List) The reasons for the current `lifecycle_state` (if any).
	Nested schema for **lifecycle_reasons**:
		* `code` - (String) A reason code for this lifecycle state:- `finalizing`: System reconciliation in progress.- `internal_error`: internal error (contact IBM support)- `resource_suspended_by_provider`: The resource has been suspended (contact IBM support)The enumerated values for this property may [expand](https://cloud.ibm.com/apidocs/vpc#property-value-expansion) in the future.
		  * Constraints: Allowable values are: `finalizing`, `internal_error`, `resource_suspended_by_provider`. The value must match regular expression `/^[a-z][a-z0-9]*(_[a-z0-9]+)*$/`.
		* `message` - (String) An explanation of the reason for this lifecycle state.
		* `more_info` - (String) Link to documentation about the reason for this lifecycle state.
		  * Constraints: The maximum length is `8000` characters. The minimum length is `10` characters. The value must match regular expression `/^http(s)?:\/\/([^\/?#]*)([^?#]*)(\\?([^#]*))?(#(.*))?$/`.
	* `lifecycle_state` - (String) The lifecycle state of the public address range authorized CIDR.
	  * Constraints: Allowable values are: `deleting`, `failed`, `pending`, `stable`, `suspended`, `updating`, `waiting`. The value must match regular expression `/^[a-z][a-z0-9]*(_[a-z0-9]+)*$/`.
	* `name` - (String) The name for this public address range authorized CIDR. The name is unique across all public address range authorized CIDRs in the region.
	  * Constraints: The maximum length is `63` characters. The minimum length is `1` character. The value must match regular expression `/^([a-z]|[a-z][-a-z0-9]*[a-z0-9]|[0-9][-a-z0-9]*([a-z]|[-a-z][-a-z0-9]*[a-z0-9]))$/`.
	* `network_prefix_length` - (Integer) The network prefix length for this public address range authorized CIDR.
	  * Constraints: The maximum value is `128`. The minimum value is `1`.
	* `origin` - (String) The origin of this public address range authorized CIDR:- `user_onboarded`: An externally procured CIDR range onboarded by the user into the  VPC infrastructure.- `provider_migrated`: A provider-managed CIDR range migrated from Classic  infrastructure to the VPC infrastructure.- `provider_vpc`: A provider-managed CIDR range allocated from the VPC infrastructure.The enumerated values for this property may[expand](https://cloud.ibm.com/apidocs/vpc#property-value-expansion) in the future.
	  * Constraints: Allowable values are: `provider_migrated`, `provider_vpc`, `user_onboarded`. The value must match regular expression `/^[a-z][a-z0-9]*(_[a-z0-9]+)*$/`.
	* `resource_group` - (List) The resource group for this public address range authorized CIDR.
	Nested schema for **resource_group**:
		* `href` - (String) The URL for this resource group.
		  * Constraints: The maximum length is `8000` characters. The minimum length is `10` characters. The value must match regular expression `/^http(s)?:\/\/([^\/?#]*)([^?#]*)(\\?([^#]*))?(#(.*))?$/`.
		* `id` - (String) The unique identifier for this resource group.
		  * Constraints: The maximum length is `32` characters. The minimum length is `32` characters. The value must match regular expression `/^[0-9a-f]{32}$/`.
		* `name` - (String) The name for this resource group.
		  * Constraints: The maximum length is `40` characters. The minimum length is `1` character. The value must match regular expression `/^[a-zA-Z0-9 _-]+$/`.
	* `resource_type` - (String) The resource type.
	  * Constraints: Allowable values are: `public_address_range_authorized_cidr`. The value must match regular expression `/^[a-z][a-z0-9]*(_[a-z0-9]+)*$/`.
	* `zone` - (List) The zone for this public address range authorized CIDR. Resources allocated from thisauthorized CIDR must reside in this zone.
	Nested schema for **zone**:
		* `href` - (String) The URL for this zone.
		  * Constraints: The maximum length is `8000` characters. The minimum length is `10` characters. The value must match regular expression `/^http(s)?:\/\/([^\/?#]*)([^?#]*)(\\?([^#]*))?(#(.*))?$/`.
		* `name` - (String) The globally unique name for this zone.
		  * Constraints: The maximum length is `63` characters. The minimum length is `1` character. The value must match regular expression `/^([a-z]|[a-z][-a-z0-9]*[a-z0-9]|[0-9][-a-z0-9]*([a-z]|[-a-z][-a-z0-9]*[a-z0-9]))$/`.

