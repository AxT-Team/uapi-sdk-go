# GetNetworkWhois200ResponseOneOf

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Registered** | Pointer to **bool** | 域名当前是否已注册。未注册域名仍返回 HTTP 200，并保留原始 WHOIS 文本。 | [optional] 
**Whois** | Pointer to **string** | WHOIS 原始文本，返回未经处理的原始 WHOIS 查询结果文本。 | [optional] 

## Methods

### NewGetNetworkWhois200ResponseOneOf

`func NewGetNetworkWhois200ResponseOneOf() *GetNetworkWhois200ResponseOneOf`

NewGetNetworkWhois200ResponseOneOf instantiates a new GetNetworkWhois200ResponseOneOf object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetNetworkWhois200ResponseOneOfWithDefaults

`func NewGetNetworkWhois200ResponseOneOfWithDefaults() *GetNetworkWhois200ResponseOneOf`

NewGetNetworkWhois200ResponseOneOfWithDefaults instantiates a new GetNetworkWhois200ResponseOneOf object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRegistered

`func (o *GetNetworkWhois200ResponseOneOf) GetRegistered() bool`

GetRegistered returns the Registered field if non-nil, zero value otherwise.

### GetRegisteredOk

`func (o *GetNetworkWhois200ResponseOneOf) GetRegisteredOk() (*bool, bool)`

GetRegisteredOk returns a tuple with the Registered field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegistered

`func (o *GetNetworkWhois200ResponseOneOf) SetRegistered(v bool)`

SetRegistered sets Registered field to given value.

### HasRegistered

`func (o *GetNetworkWhois200ResponseOneOf) HasRegistered() bool`

HasRegistered returns a boolean if a field has been set.

### GetWhois

`func (o *GetNetworkWhois200ResponseOneOf) GetWhois() string`

GetWhois returns the Whois field if non-nil, zero value otherwise.

### GetWhoisOk

`func (o *GetNetworkWhois200ResponseOneOf) GetWhoisOk() (*string, bool)`

GetWhoisOk returns a tuple with the Whois field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWhois

`func (o *GetNetworkWhois200ResponseOneOf) SetWhois(v string)`

SetWhois sets Whois field to given value.

### HasWhois

`func (o *GetNetworkWhois200ResponseOneOf) HasWhois() bool`

HasWhois returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


