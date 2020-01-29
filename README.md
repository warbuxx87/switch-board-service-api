# Alkemi | Switchboard Service API

![GitHub package.json version](https://img.shields.io/github/package-json/v/project-alkemi/alkemi-protocol) ![Built with Go](https://img.shields.io/badge/go-12.9-skyblue?style=flat&logo=go) [![Read the Docs](https://img.shields.io/badge/docs-yes-brightgreen.svg?logo=confluence)](https://alkemi.atlassian.net/wiki/spaces/ARCH/pages/93946093/Switchboard) ![Built with Swagger](https://img.shields.io/badge/swagger-2.0-red?style=flat&logo=swagger) [![The MIT License](https://img.shields.io/badge/license-MIT-orange.svg?style=flat-square&logo=read-the-docs)](http://opensource.org/licenses/MIT)

---

>This service manages the authorization for exchanges and trade pairs

## Version: 1.0.0

**Contact information:**  
Alkemi  
https://alkemi.network  
dev@alkemi.ai  

**License:** MIT

### Security
**ApiKeyAuth**  

|apiKey|*API Key*|
|---|---|
|In|header|
|Name|Authorization|

### /v1/action/retrieve_all_exchanges

#### GET
##### Summary:

Retrieve all exchanges .

##### Description:

Retrieves all exchanges and exchange information

##### Parameters

| Name | Located in | Description | Required | Schema |
| ---- | ---------- | ----------- | -------- | ---- |
| Authorization | header | Authentication header | Yes | string |

##### Responses

| Code | Description | Schema |
| ---- | ----------- | ------ |
| 200 | OK | [switch_board_service_api.AllExchangesApiResponse](#switch_board_service_api.allexchangesapiresponse) |

### /v1/action/retrieve_all_trade_pairs

#### GET
##### Summary:

Retrieve all trade pairs .

##### Description:

Retrieves all trade pair entries

##### Parameters

| Name | Located in | Description | Required | Schema |
| ---- | ---------- | ----------- | -------- | ---- |
| Authorization | header | Authentication header | Yes | string |

##### Responses

| Code | Description | Schema |
| ---- | ----------- | ------ |
| 200 | OK | [switch_board_service_api.AllTradePairsApiResponse](#switch_board_service_api.alltradepairsapiresponse) |

### /v1/action/retrieve_exchange_by_temp_token

#### POST
##### Summary:

Retrieve exchange info by temp token .

##### Description:

Retrieves all exchanges and exchange information

##### Parameters

| Name | Located in | Description | Required | Schema |
| ---- | ---------- | ----------- | -------- | ---- |
| retrieve_exchange_by_temp_token | body | Retrieves all exchanges and exchange information | Yes | [ServiceApiRequest](#serviceapirequest) |

##### Responses

| Code | Description | Schema |
| ---- | ----------- | ------ |
| 200 | OK | [switch_board_service_api.ExchangeInfoApiResponse](#switch_board_service_api.exchangeinfoapiresponse) |

### /v1/generate_new_temp_token

#### POST
##### Summary:

Generate a new temp token for a exchange

##### Description:

Generate a new temp token for a exchange

##### Parameters

| Name | Located in | Description | Required | Schema |
| ---- | ---------- | ----------- | -------- | ---- |
| generate_new_temp_token | body | Generate a new temp token for a exchange | Yes | [ServiceApiRequest](#serviceapirequest) |

##### Responses

| Code | Description | Schema |
| ---- | ----------- | ------ |
| 200 | OK | [switch_board_service_api.ExchangeInfoApiResponse](#switch_board_service_api.exchangeinfoapiresponse) |

### /v1/revoke_temp_access_token

#### POST
##### Summary:

Revokes an exchanges temp access token

##### Description:

Revokes an exchanges temp access token

##### Parameters

| Name | Located in | Description | Required | Schema |
| ---- | ---------- | ----------- | -------- | ---- |
| revoke_temp_access_token | body | Revokes an exchanges temp access token | Yes | [ServiceApiRequest](#serviceapirequest) |

##### Responses

| Code | Description | Schema |
| ---- | ----------- | ------ |
| 200 | OK | [switch_board_service_api.SuccessFailureApiResponse](#switch_board_service_api.successfailureapiresponse) |

### /v1/validate_access

#### POST
##### Summary:

Validates exchanges and service credentials

##### Description:

Validates exchanges and service credentials

##### Parameters

| Name | Located in | Description | Required | Schema |
| ---- | ---------- | ----------- | -------- | ---- |
| validate_access | body | Validates exchanges and service credentials | Yes | [validateAccessRequest](#validateaccessrequest) |

##### Responses

| Code | Description | Schema |
| ---- | ----------- | ------ |
| 200 | OK | [switch_board_service_api.SuccessFailureApiResponse](#switch_board_service_api.successfailureapiresponse) |

### Models


#### switch_board_service_api.AllExchangesApiResponse

| Name | Type | Description | Required |
| ---- | ---- | ----------- | -------- |
| error_message | string |  | No |
| exchanges | [ [switch_board_service_api.ExchangeApiModel](#switch_board_service_api.exchangeapimodel) ] |  | No |
| success | boolean |  | No |

#### switch_board_service_api.AllTradePairsApiResponse

| Name | Type | Description | Required |
| ---- | ---- | ----------- | -------- |
| error_message | string |  | No |
| success | boolean |  | No |
| trade_pairs | [ [switch_board_service_api.TradePairApiModel](#switch_board_service_api.tradepairapimodel) ] |  | No |

#### switch_board_service_api.ExchangeApiModel

| Name | Type | Description | Required |
| ---- | ---- | ----------- | -------- |
| access_token | string |  | No |
| authorized | boolean |  | No |
| exchange_authorized_trade_pairs | [ [switch_board_service_api.TradePairApiModel](#switch_board_service_api.tradepairapimodel) ] |  | No |
| name | string |  | No |
| temp_access_token | string |  | No |
| uuid | string |  | No |

#### switch_board_service_api.ExchangeInfoApiResponse

| Name | Type | Description | Required |
| ---- | ---- | ----------- | -------- |
| error_message | string |  | No |
| exchange | [switch_board_service_api.ExchangeApiModel](#switch_board_service_api.exchangeapimodel) |  | No |
| success | boolean |  | No |

#### switch_board_service_api.SuccessFailureApiResponse

| Name | Type | Description | Required |
| ---- | ---- | ----------- | -------- |
| error_message | string |  | No |
| success | boolean |  | No |

#### switch_board_service_api.TradePairApiModel

| Name | Type | Description | Required |
| ---- | ---- | ----------- | -------- |
| base_asset | string |  | No |
| name | string |  | No |
| secondary_asset | string |  | No |
| uuid | string |  | No |
