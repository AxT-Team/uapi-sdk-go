# GetSayingDaily200ResponseItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Author** | Pointer to **string** | 作者 | [optional] 
**Category** | Pointer to **string** | 所属分类 | [optional] 
**Content** | Pointer to **string** | 语料正文 | [optional] 
**ContentLength** | Pointer to **int32** | 正文长度 | [optional] 
**Corpus** | Pointer to **string** | 所属语料库 | [optional] 
**CreatedAt** | Pointer to **string** | 创建时间 | [optional] 
**MatchedTags** | Pointer to **[]string** | 命中的标签列表 | [optional] 
**Source** | Pointer to **string** | 出处/来源 | [optional] 
**Uuid** | Pointer to **string** | 语料唯一标识 | [optional] 

## Methods

### NewGetSayingDaily200ResponseItem

`func NewGetSayingDaily200ResponseItem() *GetSayingDaily200ResponseItem`

NewGetSayingDaily200ResponseItem instantiates a new GetSayingDaily200ResponseItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetSayingDaily200ResponseItemWithDefaults

`func NewGetSayingDaily200ResponseItemWithDefaults() *GetSayingDaily200ResponseItem`

NewGetSayingDaily200ResponseItemWithDefaults instantiates a new GetSayingDaily200ResponseItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthor

`func (o *GetSayingDaily200ResponseItem) GetAuthor() string`

GetAuthor returns the Author field if non-nil, zero value otherwise.

### GetAuthorOk

`func (o *GetSayingDaily200ResponseItem) GetAuthorOk() (*string, bool)`

GetAuthorOk returns a tuple with the Author field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthor

`func (o *GetSayingDaily200ResponseItem) SetAuthor(v string)`

SetAuthor sets Author field to given value.

### HasAuthor

`func (o *GetSayingDaily200ResponseItem) HasAuthor() bool`

HasAuthor returns a boolean if a field has been set.

### GetCategory

`func (o *GetSayingDaily200ResponseItem) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *GetSayingDaily200ResponseItem) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *GetSayingDaily200ResponseItem) SetCategory(v string)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *GetSayingDaily200ResponseItem) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetContent

`func (o *GetSayingDaily200ResponseItem) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *GetSayingDaily200ResponseItem) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *GetSayingDaily200ResponseItem) SetContent(v string)`

SetContent sets Content field to given value.

### HasContent

`func (o *GetSayingDaily200ResponseItem) HasContent() bool`

HasContent returns a boolean if a field has been set.

### GetContentLength

`func (o *GetSayingDaily200ResponseItem) GetContentLength() int32`

GetContentLength returns the ContentLength field if non-nil, zero value otherwise.

### GetContentLengthOk

`func (o *GetSayingDaily200ResponseItem) GetContentLengthOk() (*int32, bool)`

GetContentLengthOk returns a tuple with the ContentLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentLength

`func (o *GetSayingDaily200ResponseItem) SetContentLength(v int32)`

SetContentLength sets ContentLength field to given value.

### HasContentLength

`func (o *GetSayingDaily200ResponseItem) HasContentLength() bool`

HasContentLength returns a boolean if a field has been set.

### GetCorpus

`func (o *GetSayingDaily200ResponseItem) GetCorpus() string`

GetCorpus returns the Corpus field if non-nil, zero value otherwise.

### GetCorpusOk

`func (o *GetSayingDaily200ResponseItem) GetCorpusOk() (*string, bool)`

GetCorpusOk returns a tuple with the Corpus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCorpus

`func (o *GetSayingDaily200ResponseItem) SetCorpus(v string)`

SetCorpus sets Corpus field to given value.

### HasCorpus

`func (o *GetSayingDaily200ResponseItem) HasCorpus() bool`

HasCorpus returns a boolean if a field has been set.

### GetCreatedAt

`func (o *GetSayingDaily200ResponseItem) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *GetSayingDaily200ResponseItem) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *GetSayingDaily200ResponseItem) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *GetSayingDaily200ResponseItem) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetMatchedTags

`func (o *GetSayingDaily200ResponseItem) GetMatchedTags() []string`

GetMatchedTags returns the MatchedTags field if non-nil, zero value otherwise.

### GetMatchedTagsOk

`func (o *GetSayingDaily200ResponseItem) GetMatchedTagsOk() (*[]string, bool)`

GetMatchedTagsOk returns a tuple with the MatchedTags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatchedTags

`func (o *GetSayingDaily200ResponseItem) SetMatchedTags(v []string)`

SetMatchedTags sets MatchedTags field to given value.

### HasMatchedTags

`func (o *GetSayingDaily200ResponseItem) HasMatchedTags() bool`

HasMatchedTags returns a boolean if a field has been set.

### GetSource

`func (o *GetSayingDaily200ResponseItem) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *GetSayingDaily200ResponseItem) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *GetSayingDaily200ResponseItem) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *GetSayingDaily200ResponseItem) HasSource() bool`

HasSource returns a boolean if a field has been set.

### GetUuid

`func (o *GetSayingDaily200ResponseItem) GetUuid() string`

GetUuid returns the Uuid field if non-nil, zero value otherwise.

### GetUuidOk

`func (o *GetSayingDaily200ResponseItem) GetUuidOk() (*string, bool)`

GetUuidOk returns a tuple with the Uuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUuid

`func (o *GetSayingDaily200ResponseItem) SetUuid(v string)`

SetUuid sets Uuid field to given value.

### HasUuid

`func (o *GetSayingDaily200ResponseItem) HasUuid() bool`

HasUuid returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


