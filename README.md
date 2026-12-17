# tf-azurerm-module_reference-api_management

[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![License: CC BY-NC-ND 4.0](https://img.shields.io/badge/License-CC_BY--NC--ND_4.0-lightgrey.svg)](https://creativecommons.org/licenses/by-nc-nd/4.0/)

## Overview

This module provisions an Azure API Management instance along with all its dependencies like resource group, public IP,
private DNS zone, VNET links, DNS records, NSG, NSG subnet association etc. It is capable to provision both public and private instances.

More details about the API Management installation can be found [here](./resources/README.md)

<!-- BEGIN_TF_DOCS -->
## Requirements

| Name | Version |
|------|---------|
| <a name="requirement_terraform"></a> [terraform](#requirement\_terraform) | ~> 1.5 |
| <a name="requirement_azurerm"></a> [azurerm](#requirement\_azurerm) | ~>3.117 |

## Modules

| Name | Source | Version |
|------|--------|---------|
| <a name="module_apim"></a> [apim](#module\_apim) | terraform.registry.launch.nttdata.com/module_primitive/api_management/azurerm | ~> 1.0 |
| <a name="module_apim_apis"></a> [apim\_apis](#module\_apim\_apis) | terraform.registry.launch.nttdata.com/module_primitive/api_management_api/azurerm | ~> 1.1.0 |
| <a name="module_apim_backends"></a> [apim\_backends](#module\_apim\_backends) | terraform.registry.launch.nttdata.com/module_primitive/api_management_backend/azurerm | ~> 1.0 |
| <a name="module_apim_certificates"></a> [apim\_certificates](#module\_apim\_certificates) | terraform.registry.launch.nttdata.com/module_primitive/api_management_certificate/azurerm | ~> 1.0 |
| <a name="module_apim_default_dns_zone"></a> [apim\_default\_dns\_zone](#module\_apim\_default\_dns\_zone) | terraform.registry.launch.nttdata.com/module_primitive/private_dns_zone/azurerm | ~> 1.0 |
| <a name="module_apim_diagnostics"></a> [apim\_diagnostics](#module\_apim\_diagnostics) | terraform.registry.launch.nttdata.com/module_primitive/api_management_diagnostic/azurerm | ~> 1.0 |
| <a name="module_apim_loggers"></a> [apim\_loggers](#module\_apim\_loggers) | terraform.registry.launch.nttdata.com/module_primitive/api_management_logger/azurerm | ~> 1.0 |
| <a name="module_apim_named_values"></a> [apim\_named\_values](#module\_apim\_named\_values) | terraform.registry.launch.nttdata.com/module_primitive/api_management_named_value/azurerm | ~> 1.0 |
| <a name="module_diagnostic_setting"></a> [diagnostic\_setting](#module\_diagnostic\_setting) | terraform.registry.launch.nttdata.com/module_primitive/monitor_diagnostic_setting/azurerm | ~> 3.0 |
| <a name="module_dns_records"></a> [dns\_records](#module\_dns\_records) | terraform.registry.launch.nttdata.com/module_primitive/private_dns_records/azurerm | ~> 1.0 |
| <a name="module_key_vault_role_assignments"></a> [key\_vault\_role\_assignments](#module\_key\_vault\_role\_assignments) | terraform.registry.launch.nttdata.com/module_primitive/role_assignment/azurerm | ~> 1.0 |
| <a name="module_log_analytics_workspace"></a> [log\_analytics\_workspace](#module\_log\_analytics\_workspace) | terraform.registry.launch.nttdata.com/module_primitive/log_analytics_workspace/azurerm | ~> 1.0 |
| <a name="module_nsg"></a> [nsg](#module\_nsg) | terraform.registry.launch.nttdata.com/module_primitive/network_security_group/azurerm | ~> 1.0 |
| <a name="module_nsg_subnet_assoc"></a> [nsg\_subnet\_assoc](#module\_nsg\_subnet\_assoc) | terraform.registry.launch.nttdata.com/module_primitive/nsg_subnet_association/azurerm | ~> 1.0 |
| <a name="module_public_ip"></a> [public\_ip](#module\_public\_ip) | terraform.registry.launch.nttdata.com/module_primitive/public_ip/azurerm | ~> 1.0 |
| <a name="module_resource_group"></a> [resource\_group](#module\_resource\_group) | terraform.registry.launch.nttdata.com/module_primitive/resource_group/azurerm | ~> 1.0 |
| <a name="module_resource_names"></a> [resource\_names](#module\_resource\_names) | terraform.registry.launch.nttdata.com/module_library/resource_name/launch | ~> 1.0 |
| <a name="module_resource_names_v2"></a> [resource\_names\_v2](#module\_resource\_names\_v2) | terraform.registry.launch.nttdata.com/module_library/resource_name/launch | ~> 2.0 |
| <a name="module_vnet_links"></a> [vnet\_links](#module\_vnet\_links) | terraform.registry.launch.nttdata.com/module_primitive/private_dns_vnet_link/azurerm | ~> 1.0 |

## Resources

| Name | Type |
|------|------|
| [terraform_data.diagnostic_settings_validation](https://registry.terraform.io/providers/hashicorp/terraform/latest/docs/resources/data) | resource |

## Inputs

| Name | Description | Type | Default | Required |
|------|-------------|------|---------|:--------:|
| <a name="input_additional_location"></a> [additional\_location](#input\_additional\_location) | List of the name of the Azure Region in which the API Management Service should be expanded to. | `list(map(string))` | `[]` | no |
| <a name="input_additional_nsg_rules"></a> [additional\_nsg\_rules](#input\_additional\_nsg\_rules) | A list of additional NSG rules to be applied to the API Management subnet. Only applicable when virtual\_network\_type<br/>    is External or Internal.<br/>    Use `priority` > 105 to avoid conflicts with default rules. | <pre>list(object({<br/>    name                       = string<br/>    priority                   = number<br/>    direction                  = string<br/>    access                     = string<br/>    protocol                   = string<br/>    source_port_range          = string<br/>    destination_port_range     = string<br/>    source_address_prefix      = string<br/>    destination_address_prefix = string<br/>  }))</pre> | `[]` | no |
| <a name="input_additional_vnet_links"></a> [additional\_vnet\_links](#input\_additional\_vnet\_links) | A list of VNET IDs for which vnet links to be created with the private AKS cluster DNS Zone. Applicable only when network\_type=Internal | `map(string)` | `{}` | no |
| <a name="input_apis"></a> [apis](#input\_apis) | A map of API definitions to be created in the API Management Service. The key is the API name and the value is the API definition. | <pre>map(object({<br/>    display_name          = string<br/>    path                  = string<br/>    description           = string<br/>    protocols             = optional(list(string), ["https"])<br/>    api_type              = optional(string, "http")<br/>    service_url           = optional(string, null)<br/>    soap_pass_through     = optional(bool, null)<br/>    subscription_required = optional(bool, true)<br/>    terms_of_service_url  = optional(string, null)<br/><br/>    contact = optional(object({<br/>      name  = string<br/>      email = string<br/>      url   = string<br/>    }), null)<br/><br/>    import = optional(object({<br/>      content_format = string<br/>      content_value  = string<br/>    }), null)<br/><br/>    license = optional(object({<br/>      name = string<br/>      url  = string<br/>    }), null)<br/><br/>    policy = optional(object({<br/>      xml_content = optional(string, null)<br/>      xml_link    = optional(string, null)<br/>    }), null)<br/><br/>    operations = optional(list(object({<br/>      operation_id = string<br/>      display_name = string<br/>      method       = string<br/>      url_template = string<br/>      description  = optional(string)<br/>    })))<br/><br/>    operation_policies = optional(list(object({<br/>      operation_id = string<br/>      xml_content  = optional(string)<br/>      xml_link     = optional(string)<br/>    })))<br/>  }))</pre> | `{}` | no |
| <a name="input_backends"></a> [backends](#input\_backends) | A map of backend definitions to be created in the API Management Service. The key is the backend name and the value is the backend definition. | <pre>map(object({<br/>    url = string<br/><br/>    description = optional(string, null)<br/>    title       = optional(string, null)<br/>    protocol    = optional(string, "http")<br/><br/>    credentials = object({<br/>      authorization = optional(object({<br/>        scheme    = string<br/>        parameter = string<br/>      }), null)<br/>      certificate = optional(list(string), null)<br/>      query       = optional(map(string), null)<br/>      header      = optional(map(string), null)<br/>    })<br/><br/>    proxy = optional(object({<br/>      url      = string<br/>      username = string<br/>      password = optional(string)<br/>    }), null)<br/><br/>    service_fabric_cluster = optional(object({<br/>      client_certificate_thumbprint    = optional(string, null)<br/>      client_certificate_id            = optional(string, null)<br/>      management_endpoints             = list(string)<br/>      max_partition_resolution_retries = number<br/>      server_certificate_thumbprints   = optional(list(string), null)<br/>      server_x509_names = optional(list(object({<br/>        issuer_certificate_thumbprint = string<br/>        name                          = string<br/>      })), null)<br/>    }), null)<br/><br/>    tls = optional(object({<br/>      validate_certificate_name  = optional(bool, true)<br/>      validate_certificate_chain = optional(bool, true)<br/>    }), null)<br/><br/>    resource_id = optional(string, null)<br/>  }))</pre> | `{}` | no |
| <a name="input_certificate_configuration"></a> [certificate\_configuration](#input\_certificate\_configuration) | List of certificate configurations. The Certificate must be base encoded pfx or pem format. `certificate_password` can be null if<br/>    not present. `store_name` can be `CertificateAuthority` or `Root`. | <pre>list(object({<br/>    encoded_certificate  = string<br/>    certificate_password = string<br/>    store_name           = string<br/>  }))</pre> | `[]` | no |
| <a name="input_certificates"></a> [certificates](#input\_certificates) | A map of certificate definitions to be created in the API Management Service. The key is the certificate name and the value is the certificate definition. | <pre>map(object({<br/>    data                         = optional(string, null)<br/>    password                     = optional(string, null)<br/>    key_vault_secret_id          = optional(string, null)<br/>    key_vault_identity_client_id = optional(string, null)<br/>  }))</pre> | `{}` | no |
| <a name="input_client_certificate_enabled"></a> [client\_certificate\_enabled](#input\_client\_certificate\_enabled) | (Optional) Enforce a client certificate to be presented on each request to the gateway? This is only supported when SKU type is `Consumption`. | `bool` | `false` | no |
| <a name="input_default_ttl"></a> [default\_ttl](#input\_default\_ttl) | The default TTL for the DNS Zone | `number` | `300` | no |
| <a name="input_developer_portal_hostname_configuration"></a> [developer\_portal\_hostname\_configuration](#input\_developer\_portal\_hostname\_configuration) | Developer portal hostname configurations | `list(map(string))` | `[]` | no |
| <a name="input_diagnostic_settings"></a> [diagnostic\_settings](#input\_diagnostic\_settings) | A map of Azure Monitor diagnostic settings to create on the API Management Service. The key is the diagnostic setting name.<br/>    Logs are sent to the Log Analytics workspace created by this module (`log_analytics_workspace`) or, if that is not set,<br/>    to the existing workspace given in `log_analytics_workspace_id`.<br/>    Use `enabled_log = [{ category_group = "allLogs" }]` to capture all APIM logs and<br/>    `metrics = [{ category = "AllMetrics", enabled = true }]` to capture metrics. | <pre>map(object({<br/>    enabled_log = optional(list(object({<br/>      category_group = optional(string, "allLogs")<br/>      category       = optional(string, null)<br/>    })), [])<br/>    metrics = optional(list(object({<br/>      category = string<br/>      enabled  = optional(bool)<br/>    })), [])<br/>  }))</pre> | `{}` | no |
| <a name="input_diagnostics"></a> [diagnostics](#input\_diagnostics) | A map of diagnostics definitions to be created in the API Management Service. The key is the diagnostic identifier and the value is the diagnostic definition. | <pre>map(object({<br/>    identifier                = string<br/>    logger_name               = string<br/>    api_name                  = optional(string, null)<br/>    always_log_errors         = optional(bool, false)<br/>    http_correlation_protocol = optional(string, "W3C")<br/>    operation_name_format     = optional(string, "Name")<br/>    log_client_ip             = optional(bool, false)<br/>    sampling_percentage       = optional(number, 100)<br/>    verbosity                 = optional(string, "error")<br/>    frontend_request = optional(object({<br/>      body_bytes     = optional(number, 0)<br/>      headers_to_log = optional(list(string), [])<br/>    }), {})<br/>    frontend_response = optional(object({<br/>      body_bytes     = optional(number, 0)<br/>      headers_to_log = optional(list(string), [])<br/>    }), {})<br/>    backend_request = optional(object({<br/>      body_bytes     = optional(number, 0)<br/>      headers_to_log = optional(list(string), [])<br/>    }), {})<br/>    backend_response = optional(object({<br/>      body_bytes     = optional(number, 0)<br/>      headers_to_log = optional(list(string), [])<br/>    }), {})<br/>  }))</pre> | `{}` | no |
| <a name="input_dns_zone_suffix"></a> [dns\_zone\_suffix](#input\_dns\_zone\_suffix) | The DNS Zone suffix for APIM private DNS Zone. Default is `azure-api.net` for Public Cloud<br/>    For gov cloud it may be different | `string` | `"azure-api.net"` | no |
| <a name="input_enable_http2"></a> [enable\_http2](#input\_enable\_http2) | Should HTTP/2 be supported by the API Management Service? | `bool` | `false` | no |
| <a name="input_enable_sign_in"></a> [enable\_sign\_in](#input\_enable\_sign\_in) | Should anonymous users be redirected to the sign in page? | `bool` | `false` | no |
| <a name="input_enable_sign_up"></a> [enable\_sign\_up](#input\_enable\_sign\_up) | Can users sign up on the development portal? | `bool` | `false` | no |
| <a name="input_environment"></a> [environment](#input\_environment) | Environment in which the resource should be provisioned like dev, qa, prod etc. | `string` | `"dev"` | no |
| <a name="input_environment_number"></a> [environment\_number](#input\_environment\_number) | The environment count for the respective environment. Defaults to 000. Increments in value of 1 | `string` | `"000"` | no |
| <a name="input_gateway_disabled"></a> [gateway\_disabled](#input\_gateway\_disabled) | (Optional) Disable the gateway in main region? This is only supported when `additional_location` is set. | `bool` | `false` | no |
| <a name="input_identity_ids"></a> [identity\_ids](#input\_identity\_ids) | A list of IDs for User Assigned Managed Identity resources to be assigned. This is required when type is set to UserAssigned or SystemAssigned, UserAssigned. | `list(string)` | `[]` | no |
| <a name="input_identity_type"></a> [identity\_type](#input\_identity\_type) | Type of Managed Service Identity that should be configured on this API Management Service | `string` | `"SystemAssigned"` | no |
| <a name="input_key_vaults"></a> [key\_vaults](#input\_key\_vaults) | A map of Key Vaults that the API Management Service will be given read access to | `map(string)` | `{}` | no |
| <a name="input_log_analytics_workspace"></a> [log\_analytics\_workspace](#input\_log\_analytics\_workspace) | (Optional) When set, a Log Analytics workspace is created by this module and used as the destination for `diagnostic_settings`.<br/>    Takes precedence over `log_analytics_workspace_id`. | <pre>object({<br/>    sku               = string<br/>    retention_in_days = number<br/>    daily_quota_gb    = optional(number)<br/>    identity = optional(object({<br/>      type         = string<br/>      identity_ids = optional(list(string))<br/>    }))<br/>    local_authentication_disabled = optional(bool)<br/>  })</pre> | `null` | no |
| <a name="input_log_analytics_workspace_id"></a> [log\_analytics\_workspace\_id](#input\_log\_analytics\_workspace\_id) | (Optional) The ID of an existing Log Analytics workspace to send `diagnostic_settings` data to. Ignored when `log_analytics_workspace` is set. | `string` | `null` | no |
| <a name="input_loggers"></a> [loggers](#input\_loggers) | A map of logger definitions to be created in the API Management Service. The key is the logger name and the value is the logger definition. | <pre>map(object({<br/>    description = optional(string, null)<br/>    buffered    = optional(bool, true)<br/><br/>    application_insights = optional(object({<br/>      instrumentation_key = string<br/>    }), null)<br/><br/>    eventhub = optional(object({<br/>      name                             = string<br/>      connection_string                = optional(string, null)<br/>      user_assigned_identity_client_id = optional(string, null)<br/>      endpoint_uri                     = optional(string, null)<br/>    }), null)<br/>  }))</pre> | `{}` | no |
| <a name="input_management_hostname_configuration"></a> [management\_hostname\_configuration](#input\_management\_hostname\_configuration) | List of management hostname configurations | `list(map(string))` | `[]` | no |
| <a name="input_min_api_version"></a> [min\_api\_version](#input\_min\_api\_version) | (Optional) The version which the control plane API calls to API Management service are limited with version equal to or newer than. | `string` | `null` | no |
| <a name="input_named_values"></a> [named\_values](#input\_named\_values) | A map of named value definitions to be created in the API Management Service. | <pre>map(object({<br/>    display_name = optional(string, null)<br/>    value        = optional(string, null)<br/>    secret       = optional(bool, false)<br/>    value_from_key_vault = optional(object({<br/>      secret_id          = string<br/>      identity_client_id = optional(string, null)<br/>    }), null)<br/>  }))</pre> | `{}` | no |
| <a name="input_notification_sender_email"></a> [notification\_sender\_email](#input\_notification\_sender\_email) | Email address from which the notification will be sent | `string` | `null` | no |
| <a name="input_policy_configuration"></a> [policy\_configuration](#input\_policy\_configuration) | Map of policy configuration | `map(string)` | `{}` | no |
| <a name="input_portal_hostname_configuration"></a> [portal\_hostname\_configuration](#input\_portal\_hostname\_configuration) | Legacy portal hostname configurations | `list(map(string))` | `[]` | no |
| <a name="input_product_family"></a> [product\_family](#input\_product\_family) | (Required) Name of the product family for which the resource is created.<br/>    Example: org\_name, department\_name. | `string` | `"dso"` | no |
| <a name="input_product_service"></a> [product\_service](#input\_product\_service) | (Required) Name of the product service for which the resource is created.<br/>    For example, backend, frontend, middleware etc. | `string` | `"apim"` | no |
| <a name="input_proxy_hostname_configuration"></a> [proxy\_hostname\_configuration](#input\_proxy\_hostname\_configuration) | List of proxy hostname configurations | `list(map(string))` | `[]` | no |
| <a name="input_public_network_access_enabled"></a> [public\_network\_access\_enabled](#input\_public\_network\_access\_enabled) | Should the API Management Service be accessible from the public internet?<br/>    This option is applicable only to the Management plane, not the API gateway or Developer portal.<br/>    It is required to be true on the creation.<br/>    For sku=Developer/Premium and network\_type=Internal, it must be true.<br/>    It can only be set to false if there is at least one approve private endpoint connection. | `bool` | `true` | no |
| <a name="input_publisher_email"></a> [publisher\_email](#input\_publisher\_email) | The email of publisher/company. | `string` | n/a | yes |
| <a name="input_publisher_name"></a> [publisher\_name](#input\_publisher\_name) | The name of publisher/company. | `string` | n/a | yes |
| <a name="input_region"></a> [region](#input\_region) | Azure Region in which the infra needs to be provisioned | `string` | `"eastus"` | no |
| <a name="input_resource_group_name"></a> [resource\_group\_name](#input\_resource\_group\_name) | Name of the resource group. If not specified, this module will create a resource group. | `string` | `null` | no |
| <a name="input_resource_names_map"></a> [resource\_names\_map](#input\_resource\_names\_map) | A map of key to resource\_name that will be used by tf-launch-module\_library-resource\_name to generate resource names | <pre>map(object(<br/>    {<br/>      name       = string<br/>      max_length = optional(number, 60)<br/>    }<br/>  ))</pre> | <pre>{<br/>  "apim": {<br/>    "max_length": 60,<br/>    "name": "apim"<br/>  },<br/>  "key_vault": {<br/>    "max_length": 24,<br/>    "name": "kv"<br/>  },<br/>  "log_analytics_workspace": {<br/>    "max_length": 60,<br/>    "name": "law"<br/>  },<br/>  "nsg": {<br/>    "max_length": 60,<br/>    "name": "nsg"<br/>  },<br/>  "public_ip": {<br/>    "max_length": 60,<br/>    "name": "pip"<br/>  },<br/>  "resource_group": {<br/>    "max_length": 60,<br/>    "name": "rg"<br/>  }<br/>}</pre> | no |
| <a name="input_resource_names_version"></a> [resource\_names\_version](#input\_resource\_names\_version) | Major version of the resource names module to use | `string` | `"1"` | no |
| <a name="input_resource_number"></a> [resource\_number](#input\_resource\_number) | The resource count for the respective resource. Defaults to 000. Increments in value of 1 | `string` | `"000"` | no |
| <a name="input_scm_hostname_configuration"></a> [scm\_hostname\_configuration](#input\_scm\_hostname\_configuration) | List of scm hostname configurations | `list(map(string))` | `[]` | no |
| <a name="input_security_configuration"></a> [security\_configuration](#input\_security\_configuration) | Map of security configuration | `map(string)` | `{}` | no |
| <a name="input_sku_name"></a> [sku\_name](#input\_sku\_name) | String consisting of two parts separated by an underscore. The fist part is the name, valid values include: Developer,<br/>    Basic, Standard and Premium. The second part is the capacity. Default is Developer\_1. | `string` | `"Developer_1"` | no |
| <a name="input_tags"></a> [tags](#input\_tags) | A mapping of tags to assign to the resource. | `map(string)` | `{}` | no |
| <a name="input_terms_of_service_configuration"></a> [terms\_of\_service\_configuration](#input\_terms\_of\_service\_configuration) | Map of terms of service configuration | `list(map(string))` | <pre>[<br/>  {<br/>    "consent_required": false,<br/>    "enabled": false,<br/>    "text": ""<br/>  }<br/>]</pre> | no |
| <a name="input_virtual_network_configuration"></a> [virtual\_network\_configuration](#input\_virtual\_network\_configuration) | The id(s) of the subnet(s) that will be used for the API Management. Required when virtual\_network\_type is External or Internal<br/>    that is in the SKUs - Premium and Developer | `list(string)` | `[]` | no |
| <a name="input_virtual_network_type"></a> [virtual\_network\_type](#input\_virtual\_network\_type) | The type of virtual network you want to use, valid values include: None, External, Internal.<br/>    External and Internal are only supported in the SKUs - Premium and Developer | `string` | `"None"` | no |
| <a name="input_zones"></a> [zones](#input\_zones) | (Optional) Specifies a list of Availability Zones in which this API Management service should be located. Changing this<br/>    forces a new API Management service to be created. Supported in Premium Tier. | `list(number)` | `[]` | no |

## Outputs

| Name | Description |
|------|-------------|
| <a name="output_api_management_additional_location"></a> [api\_management\_additional\_location](#output\_api\_management\_additional\_location) | Map listing gateway\_regional\_url and public\_ip\_addresses associated |
| <a name="output_api_management_apis"></a> [api\_management\_apis](#output\_api\_management\_apis) | List of APIs created in the API Management Service |
| <a name="output_api_management_backends"></a> [api\_management\_backends](#output\_api\_management\_backends) | List of backends created in the API Management Service |
| <a name="output_api_management_certificates"></a> [api\_management\_certificates](#output\_api\_management\_certificates) | List of certificates created in the API Management Service |
| <a name="output_api_management_diagnostic_settings"></a> [api\_management\_diagnostic\_settings](#output\_api\_management\_diagnostic\_settings) | Map of Azure Monitor diagnostic settings created on the API Management Service |
| <a name="output_api_management_diagnostics"></a> [api\_management\_diagnostics](#output\_api\_management\_diagnostics) | List of diagnostics created in the API Management Service |
| <a name="output_api_management_gateway_regional_url"></a> [api\_management\_gateway\_regional\_url](#output\_api\_management\_gateway\_regional\_url) | The Region URL for the Gateway of the API Management Service |
| <a name="output_api_management_gateway_url"></a> [api\_management\_gateway\_url](#output\_api\_management\_gateway\_url) | The URL of the Gateway for the API Management Service |
| <a name="output_api_management_id"></a> [api\_management\_id](#output\_api\_management\_id) | The ID of the API Management Service |
| <a name="output_api_management_identity"></a> [api\_management\_identity](#output\_api\_management\_identity) | The identity of the API Management |
| <a name="output_api_management_loggers"></a> [api\_management\_loggers](#output\_api\_management\_loggers) | List of loggers created in the API Management Service |
| <a name="output_api_management_management_api_url"></a> [api\_management\_management\_api\_url](#output\_api\_management\_management\_api\_url) | The URL for the Management API associated with this API Management service |
| <a name="output_api_management_name"></a> [api\_management\_name](#output\_api\_management\_name) | The name of the API Management Service |
| <a name="output_api_management_portal_url"></a> [api\_management\_portal\_url](#output\_api\_management\_portal\_url) | The URL for the Publisher Portal associated with this API Management service |
| <a name="output_api_management_private_ip_addresses"></a> [api\_management\_private\_ip\_addresses](#output\_api\_management\_private\_ip\_addresses) | The Private IP addresses of the API Management Service |
| <a name="output_api_management_public_ip_addresses"></a> [api\_management\_public\_ip\_addresses](#output\_api\_management\_public\_ip\_addresses) | The Public IP addresses of the API Management Service |
| <a name="output_api_management_scm_url"></a> [api\_management\_scm\_url](#output\_api\_management\_scm\_url) | The URL for the SCM Endpoint associated with this API Management service |
| <a name="output_log_analytics_workspace_id"></a> [log\_analytics\_workspace\_id](#output\_log\_analytics\_workspace\_id) | The ID of the Log Analytics workspace created by this module, or null if it was not created |
| <a name="output_public_ip_address"></a> [public\_ip\_address](#output\_public\_ip\_address) | n/a |
| <a name="output_resource_group_name"></a> [resource\_group\_name](#output\_resource\_group\_name) | n/a |
<!-- END_TF_DOCS -->

## Module Development

### Pre-Requisites

The following commands should be available on your system:

- `asdf` or `mise`
- `make`
- `python3` (for pre-commit)

Additionally, your `git` user and email must be configured. Run the `make configure` command from the root of the repository to ensure that you meet these requirements.

### Pre-Commit hooks

The [.pre-commit-config.yaml](.pre-commit-config.yaml) file defines certain `pre-commit` hooks that are relevant to Terraform and Golang, as well as some common linting tasks. These will be configured for you when you run `make configure`.

### Local Validation

You should validate the changes you make to any module locally, prior to pushing your changes in a branch to GitHub.

1. Ensure that you have run `make configure` successfully.

2. Ensure you are signed into the appropriate cloud provider (e.g. AWS or Azure) for the module under test in your current console session.

3. Run the Terraform and Golang linters with the following command:

```
make lint
```

4. Once you have satisfied the linters, the following command will build example infrastructure in your configured cloud, run the tests, and then tear down the infrastructure it created:

```
make test
```

The pre-commit validations, as well as the `make lint` and `make test` targets, will all be performed in CI. Running these validations locally prior to opening a PR helps ensure a smooth review and merge process.

### Review & Merge Process

Once your change has been tested locally and your branch pushed up, open a new Pull Request for your branch to the default (main) branch of this repository.

The title of your Pull Request will determine the version bump for this change, and the title must be in [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/#specification) format in order to merge. A breaking change will trigger a major version bump, a feature will trigger a minor version bump, and all other types will trigger a patch version bump.

Ensure your CI workflows are passing; seek approval from teammates and address any feedback; seek any explicit approvals required by the CODEOWNERS file. You may merge the PR as soon as all requirements are met, and a new release and tag will be automatically created for you.

### Automatic Updates

The shared configuration and workflow files in this repository are largely managed through the [launch-terraform-skeleton](https://github.com/launchbynttdata/launch-terraform-skeleton) repository. Outside of perhaps the `.gitignore` to account for specific files being generated by certain Terraform modules (e.g. Lambda functions), there should not be much cause to update these files on a per-repo basis, and making changes to them individually is discouraged.

If desired, you can check for and run these updates locally in a branch if you have the `copier` tool installed. Some example commands are included below:

```
# Check for updates, optionally checking prerelease versions
copier check-update [--prereleases]

# Run an update, using default answers if there are any. We use tasks, which requires --trust to be set.
copier update --defaults --trust [--prereleases]

# Recopy from the source, and --overwrite all templated files in the process
copier recopy --defaults --trust --overwrite [--prereleases]
```

Automatic updates will run through a scheduled workflow, and if the post-update tests are successful, the Pull Request created will automatically merge. Conflicts in the update or failures to test may leave a Pull Request outstanding, which needs to be addressed by a Launch Engineer.
