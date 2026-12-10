---
layout: "ibm"
page_title: "IBM : ibm_is_network_link_profiles"
description: |-
  Get information about network link profiles
subcategory: "VPC infrastructure"
---

# ibm_is_network_link_profiles

Provides a read-only data source to retrieve the list of network link profiles. You can then reference the fields of the data source in other resources within the same configuration by using interpolation syntax.

## Example Usage

```terraform
data "ibm_is_network_link_profiles" "example" {
}
```

## Attribute Reference

After your data source is created, you can read values from the following attributes.

- `id` - The unique identifier of the data source.
- `profiles` - (List) Collection of network link profiles.
	Nested schema for **profiles**:
	- `bandwidth` - (Integer) The bandwidth (in gigabits per second) for network links with this profile.
	- `family` - (String) The product family this network link profile belongs to.
	- `href` - (String) The URL for this network link profile.
	- `name` - (String) The globally unique name for this network link profile.
	- `resource_type` - (String) The resource type.
