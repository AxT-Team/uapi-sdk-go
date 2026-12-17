# GetSayingRandom200ResponseOneOf1

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentTime** | Pointer to **string** | 仅 moment 模式返回，服务器当前时间，ISO 8601 格式。 | [optional] 
**Date** | Pointer to **string** | 仅 daily 模式返回，对应日期，格式 YYYY-MM-DD。 | [optional] 
**Item** | Pointer to [**GetSayingRandom200ResponseOneOf1Item**](GetSayingRandom200ResponseOneOf1Item.md) |  | [optional] 
**Mode** | Pointer to **string** | 当前运行模式。 | [optional] 
**Scene** | Pointer to [**GetSayingRandom200ResponseOneOf1Scene**](GetSayingRandom200ResponseOneOf1Scene.md) |  | [optional] 
**Seed** | Pointer to **string** | 当次结果的确定性种子。 | [optional] 
**TimeSegment** | Pointer to **string** | 仅 moment 模式返回，命中的时段标识。 | [optional] 

## Methods

### NewGetSayingRandom200ResponseOneOf1

`func NewGetSayingRandom200ResponseOneOf1() *GetSayingRandom200ResponseOneOf1`

NewGetSayingRandom200ResponseOneOf1 instantiates a new GetSayingRandom200ResponseOneOf1 object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetSayingRandom200ResponseOneOf1WithDefaults

`func NewGetSayingRandom200ResponseOneOf1WithDefaults() *GetSayingRandom200ResponseOneOf1`

NewGetSayingRandom200ResponseOneOf1WithDefaults instantiates a new GetSayingRandom200ResponseOneOf1 object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentTime

`func (o *GetSayingRandom200ResponseOneOf1) GetCurrentTime() string`

GetCurrentTime returns the CurrentTime field if non-nil, zero value otherwise.

### GetCurrentTimeOk

`func (o *GetSayingRandom200ResponseOneOf1) GetCurrentTimeOk() (*string, bool)`

GetCurrentTimeOk returns a tuple with the CurrentTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentTime

`func (o *GetSayingRandom200ResponseOneOf1) SetCurrentTime(v string)`

SetCurrentTime sets CurrentTime field to given value.

### HasCurrentTime

`func (o *GetSayingRandom200ResponseOneOf1) HasCurrentTime() bool`

HasCurrentTime returns a boolean if a field has been set.

### GetDate

`func (o *GetSayingRandom200ResponseOneOf1) GetDate() string`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *GetSayingRandom200ResponseOneOf1) GetDateOk() (*string, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *GetSayingRandom200ResponseOneOf1) SetDate(v string)`

SetDate sets Date field to given value.

### HasDate

`func (o *GetSayingRandom200ResponseOneOf1) HasDate() bool`

HasDate returns a boolean if a field has been set.

### GetItem

`func (o *GetSayingRandom200ResponseOneOf1) GetItem() GetSayingRandom200ResponseOneOf1Item`

GetItem returns the Item field if non-nil, zero value otherwise.

### GetItemOk

`func (o *GetSayingRandom200ResponseOneOf1) GetItemOk() (*GetSayingRandom200ResponseOneOf1Item, bool)`

GetItemOk returns a tuple with the Item field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItem

`func (o *GetSayingRandom200ResponseOneOf1) SetItem(v GetSayingRandom200ResponseOneOf1Item)`

SetItem sets Item field to given value.

### HasItem

`func (o *GetSayingRandom200ResponseOneOf1) HasItem() bool`

HasItem returns a boolean if a field has been set.

### GetMode

`func (o *GetSayingRandom200ResponseOneOf1) GetMode() string`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *GetSayingRandom200ResponseOneOf1) GetModeOk() (*string, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *GetSayingRandom200ResponseOneOf1) SetMode(v string)`

SetMode sets Mode field to given value.

### HasMode

`func (o *GetSayingRandom200ResponseOneOf1) HasMode() bool`

HasMode returns a boolean if a field has been set.

### GetScene

`func (o *GetSayingRandom200ResponseOneOf1) GetScene() GetSayingRandom200ResponseOneOf1Scene`

GetScene returns the Scene field if non-nil, zero value otherwise.

### GetSceneOk

`func (o *GetSayingRandom200ResponseOneOf1) GetSceneOk() (*GetSayingRandom200ResponseOneOf1Scene, bool)`

GetSceneOk returns a tuple with the Scene field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScene

`func (o *GetSayingRandom200ResponseOneOf1) SetScene(v GetSayingRandom200ResponseOneOf1Scene)`

SetScene sets Scene field to given value.

### HasScene

`func (o *GetSayingRandom200ResponseOneOf1) HasScene() bool`

HasScene returns a boolean if a field has been set.

### GetSeed

`func (o *GetSayingRandom200ResponseOneOf1) GetSeed() string`

GetSeed returns the Seed field if non-nil, zero value otherwise.

### GetSeedOk

`func (o *GetSayingRandom200ResponseOneOf1) GetSeedOk() (*string, bool)`

GetSeedOk returns a tuple with the Seed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeed

`func (o *GetSayingRandom200ResponseOneOf1) SetSeed(v string)`

SetSeed sets Seed field to given value.

### HasSeed

`func (o *GetSayingRandom200ResponseOneOf1) HasSeed() bool`

HasSeed returns a boolean if a field has been set.

### GetTimeSegment

`func (o *GetSayingRandom200ResponseOneOf1) GetTimeSegment() string`

GetTimeSegment returns the TimeSegment field if non-nil, zero value otherwise.

### GetTimeSegmentOk

`func (o *GetSayingRandom200ResponseOneOf1) GetTimeSegmentOk() (*string, bool)`

GetTimeSegmentOk returns a tuple with the TimeSegment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeSegment

`func (o *GetSayingRandom200ResponseOneOf1) SetTimeSegment(v string)`

SetTimeSegment sets TimeSegment field to given value.

### HasTimeSegment

`func (o *GetSayingRandom200ResponseOneOf1) HasTimeSegment() bool`

HasTimeSegment returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


