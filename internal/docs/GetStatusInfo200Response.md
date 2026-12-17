# GetStatusInfo200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GoVersion** | Pointer to **string** | Go 运行时版本 | [optional] 
**Platform** | Pointer to **string** | 运行平台 | [optional] 
**Version** | Pointer to **string** | 应用版本号 | [optional] 

## Methods

### NewGetStatusInfo200Response

`func NewGetStatusInfo200Response() *GetStatusInfo200Response`

NewGetStatusInfo200Response instantiates a new GetStatusInfo200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetStatusInfo200ResponseWithDefaults

`func NewGetStatusInfo200ResponseWithDefaults() *GetStatusInfo200Response`

NewGetStatusInfo200ResponseWithDefaults instantiates a new GetStatusInfo200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGoVersion

`func (o *GetStatusInfo200Response) GetGoVersion() string`

GetGoVersion returns the GoVersion field if non-nil, zero value otherwise.

### GetGoVersionOk

`func (o *GetStatusInfo200Response) GetGoVersionOk() (*string, bool)`

GetGoVersionOk returns a tuple with the GoVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGoVersion

`func (o *GetStatusInfo200Response) SetGoVersion(v string)`

SetGoVersion sets GoVersion field to given value.

### HasGoVersion

`func (o *GetStatusInfo200Response) HasGoVersion() bool`

HasGoVersion returns a boolean if a field has been set.

### GetPlatform

`func (o *GetStatusInfo200Response) GetPlatform() string`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *GetStatusInfo200Response) GetPlatformOk() (*string, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *GetStatusInfo200Response) SetPlatform(v string)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *GetStatusInfo200Response) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.

### GetVersion

`func (o *GetStatusInfo200Response) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *GetStatusInfo200Response) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *GetStatusInfo200Response) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *GetStatusInfo200Response) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


