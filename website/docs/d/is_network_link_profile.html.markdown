---
layout: "ibm"
page_title: "IBM : ibm_is_network_link_profile"
description: |-
  Get information about a network link profile
subcategory: "VPC infrastructure"
---

# ibm_is_network_link_profile

Provides a read-only data source to retrieve information about a network link profile. You can then reference the fields of the data source in other resources within the same configuration by using interpolation syntax.

## Example Usage

```terraform
data "ibm_is_network_link_profiles" "example" {
}

data "ibm_is_network_link_profile" "example" {
  name = data.ibm_is_network_link_profiles.example.profiles.0.name
}
```

## Argument Reference

You can specify the following arguments for this data source.

- `name` - (Required, String) The network link profile name.

## Attribute Reference

After your data source is created, you can read values from the following attributes.

- `bandwidth` - (Integer) The bandwidth (in gigabits per second) for network links with this profile.
- `family` - (String) The product family this network link profile belongs to.
- `href` - (String) The URL for this network link profile.
- `id` - (String) The name of the network link profile.
- `resource_type` - (String) The resource type.
