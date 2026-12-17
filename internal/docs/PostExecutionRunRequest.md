# PostExecutionRunRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | **string** | 完整的源代码内容。最大 65536 字节。 | 
**Language** | **string** | 编程语言及其推荐标识符。 | 
**Network** | Pointer to [**PostExecutionRunRequestNetwork**](PostExecutionRunRequestNetwork.md) |  | [optional] 
**Packs** | Pointer to **[]string** | 请求加载的第三方库运行包。可选值：python-libs、node-libs（JavaScript/TypeScript 共用）、go-libs、c-libs、cpp-libs。各包包含的库请见[支持的库列表](#enum-list)。不需要时传空数组 [] 或不传。 | [optional] 
**Stdin** | Pointer to **string** | 传递给程序的标准输入流内容。最大 65536 字节。 | [optional] 
**TimeoutMs** | Pointer to **int32** | 用户程序的执行超时时间（毫秒）。范围 1 - 30000。 | [optional] 

## Methods

### NewPostExecutionRunRequest

`func NewPostExecutionRunRequest(code string, language string, ) *PostExecutionRunRequest`

NewPostExecutionRunRequest instantiates a new PostExecutionRunRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPostExecutionRunRequestWithDefaults

`func NewPostExecutionRunRequestWithDefaults() *PostExecutionRunRequest`

NewPostExecutionRunRequestWithDefaults instantiates a new PostExecutionRunRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *PostExecutionRunRequest) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *PostExecutionRunRequest) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *PostExecutionRunRequest) SetCode(v string)`

SetCode sets Code field to given value.


### GetLanguage

`func (o *PostExecutionRunRequest) GetLanguage() string`

GetLanguage returns the Language field if non-nil, zero value otherwise.

### GetLanguageOk

`func (o *PostExecutionRunRequest) GetLanguageOk() (*string, bool)`

GetLanguageOk returns a tuple with the Language field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanguage

`func (o *PostExecutionRunRequest) SetLanguage(v string)`

SetLanguage sets Language field to given value.


### GetNetwork

`func (o *PostExecutionRunRequest) GetNetwork() PostExecutionRunRequestNetwork`

GetNetwork returns the Network field if non-nil, zero value otherwise.

### GetNetworkOk

`func (o *PostExecutionRunRequest) GetNetworkOk() (*PostExecutionRunRequestNetwork, bool)`

GetNetworkOk returns a tuple with the Network field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetwork

`func (o *PostExecutionRunRequest) SetNetwork(v PostExecutionRunRequestNetwork)`

SetNetwork sets Network field to given value.

### HasNetwork

`func (o *PostExecutionRunRequest) HasNetwork() bool`

HasNetwork returns a boolean if a field has been set.

### GetPacks

`func (o *PostExecutionRunRequest) GetPacks() []string`

GetPacks returns the Packs field if non-nil, zero value otherwise.

### GetPacksOk

`func (o *PostExecutionRunRequest) GetPacksOk() (*[]string, bool)`

GetPacksOk returns a tuple with the Packs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPacks

`func (o *PostExecutionRunRequest) SetPacks(v []string)`

SetPacks sets Packs field to given value.

### HasPacks

`func (o *PostExecutionRunRequest) HasPacks() bool`

HasPacks returns a boolean if a field has been set.

### GetStdin

`func (o *PostExecutionRunRequest) GetStdin() string`

GetStdin returns the Stdin field if non-nil, zero value otherwise.

### GetStdinOk

`func (o *PostExecutionRunRequest) GetStdinOk() (*string, bool)`

GetStdinOk returns a tuple with the Stdin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStdin

`func (o *PostExecutionRunRequest) SetStdin(v string)`

SetStdin sets Stdin field to given value.

### HasStdin

`func (o *PostExecutionRunRequest) HasStdin() bool`

HasStdin returns a boolean if a field has been set.

### GetTimeoutMs

`func (o *PostExecutionRunRequest) GetTimeoutMs() int32`

GetTimeoutMs returns the TimeoutMs field if non-nil, zero value otherwise.

### GetTimeoutMsOk

`func (o *PostExecutionRunRequest) GetTimeoutMsOk() (*int32, bool)`

GetTimeoutMsOk returns a tuple with the TimeoutMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeoutMs

`func (o *PostExecutionRunRequest) SetTimeoutMs(v int32)`

SetTimeoutMs sets TimeoutMs field to given value.

### HasTimeoutMs

`func (o *PostExecutionRunRequest) HasTimeoutMs() bool`

HasTimeoutMs returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


