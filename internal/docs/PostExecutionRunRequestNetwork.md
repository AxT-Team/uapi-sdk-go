# PostExecutionRunRequestNetwork

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AllowHosts** | Pointer to **[]string** | public 模式下允许访问的主机列表（限纯域名或IP）。最多 16 项。 | [optional] 
**AllowPorts** | Pointer to **[]int32** | public 模式下允许访问的目标端口。未提供时默认为 80 和 443。 | [optional] 
**Mode** | Pointer to **string** | offline: 完全断网；public: 受控公网访问；internal: 自由访问网络。 | [optional] 

## Methods

### NewPostExecutionRunRequestNetwork

`func NewPostExecutionRunRequestNetwork() *PostExecutionRunRequestNetwork`

NewPostExecutionRunRequestNetwork instantiates a new PostExecutionRunRequestNetwork object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPostExecutionRunRequestNetworkWithDefaults

`func NewPostExecutionRunRequestNetworkWithDefaults() *PostExecutionRunRequestNetwork`

NewPostExecutionRunRequestNetworkWithDefaults instantiates a new PostExecutionRunRequestNetwork object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAllowHosts

`func (o *PostExecutionRunRequestNetwork) GetAllowHosts() []string`

GetAllowHosts returns the AllowHosts field if non-nil, zero value otherwise.

### GetAllowHostsOk

`func (o *PostExecutionRunRequestNetwork) GetAllowHostsOk() (*[]string, bool)`

GetAllowHostsOk returns a tuple with the AllowHosts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowHosts

`func (o *PostExecutionRunRequestNetwork) SetAllowHosts(v []string)`

SetAllowHosts sets AllowHosts field to given value.

### HasAllowHosts

`func (o *PostExecutionRunRequestNetwork) HasAllowHosts() bool`

HasAllowHosts returns a boolean if a field has been set.

### GetAllowPorts

`func (o *PostExecutionRunRequestNetwork) GetAllowPorts() []int32`

GetAllowPorts returns the AllowPorts field if non-nil, zero value otherwise.

### GetAllowPortsOk

`func (o *PostExecutionRunRequestNetwork) GetAllowPortsOk() (*[]int32, bool)`

GetAllowPortsOk returns a tuple with the AllowPorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowPorts

`func (o *PostExecutionRunRequestNetwork) SetAllowPorts(v []int32)`

SetAllowPorts sets AllowPorts field to given value.

### HasAllowPorts

`func (o *PostExecutionRunRequestNetwork) HasAllowPorts() bool`

HasAllowPorts returns a boolean if a field has been set.

### GetMode

`func (o *PostExecutionRunRequestNetwork) GetMode() string`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *PostExecutionRunRequestNetwork) GetModeOk() (*string, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *PostExecutionRunRequestNetwork) SetMode(v string)`

SetMode sets Mode field to given value.

### HasMode

`func (o *PostExecutionRunRequestNetwork) HasMode() bool`

HasMode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


