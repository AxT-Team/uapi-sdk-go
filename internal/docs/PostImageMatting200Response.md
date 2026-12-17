# PostImageMatting200Response

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Format** | Pointer to **string** | 实际响应的图片格式。 | [optional] 
**Height** | Pointer to **int32** | 结果图片的实际高度（像素）。 | [optional] 
**ImageBase64** | Pointer to **string** | 处理后的结果图片 Base64 字符串（不含 Data URI 前缀，可直接渲染或保存）。 | [optional] 
**ImageName** | Pointer to **string** | 结果图片文件名。仅当请求中传入了 image_name 或上传了 file 时才会返回。 | [optional] 
**MattingMs** | Pointer to **float32** | 图像抠图推理的耗时，单位毫秒。 | [optional] 
**Model** | Pointer to **string** | 本次推理实际命中的分割模型。 | [optional] 
**Output** | Pointer to **string** | 实际使用的输出模式。 | [optional] 
**Width** | Pointer to **int32** | 结果图片的实际宽度（像素）。 | [optional] 

## Methods

### NewPostImageMatting200Response

`func NewPostImageMatting200Response() *PostImageMatting200Response`

NewPostImageMatting200Response instantiates a new PostImageMatting200Response object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPostImageMatting200ResponseWithDefaults

`func NewPostImageMatting200ResponseWithDefaults() *PostImageMatting200Response`

NewPostImageMatting200ResponseWithDefaults instantiates a new PostImageMatting200Response object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFormat

`func (o *PostImageMatting200Response) GetFormat() string`

GetFormat returns the Format field if non-nil, zero value otherwise.

### GetFormatOk

`func (o *PostImageMatting200Response) GetFormatOk() (*string, bool)`

GetFormatOk returns a tuple with the Format field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormat

`func (o *PostImageMatting200Response) SetFormat(v string)`

SetFormat sets Format field to given value.

### HasFormat

`func (o *PostImageMatting200Response) HasFormat() bool`

HasFormat returns a boolean if a field has been set.

### GetHeight

`func (o *PostImageMatting200Response) GetHeight() int32`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *PostImageMatting200Response) GetHeightOk() (*int32, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *PostImageMatting200Response) SetHeight(v int32)`

SetHeight sets Height field to given value.

### HasHeight

`func (o *PostImageMatting200Response) HasHeight() bool`

HasHeight returns a boolean if a field has been set.

### GetImageBase64

`func (o *PostImageMatting200Response) GetImageBase64() string`

GetImageBase64 returns the ImageBase64 field if non-nil, zero value otherwise.

### GetImageBase64Ok

`func (o *PostImageMatting200Response) GetImageBase64Ok() (*string, bool)`

GetImageBase64Ok returns a tuple with the ImageBase64 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageBase64

`func (o *PostImageMatting200Response) SetImageBase64(v string)`

SetImageBase64 sets ImageBase64 field to given value.

### HasImageBase64

`func (o *PostImageMatting200Response) HasImageBase64() bool`

HasImageBase64 returns a boolean if a field has been set.

### GetImageName

`func (o *PostImageMatting200Response) GetImageName() string`

GetImageName returns the ImageName field if non-nil, zero value otherwise.

### GetImageNameOk

`func (o *PostImageMatting200Response) GetImageNameOk() (*string, bool)`

GetImageNameOk returns a tuple with the ImageName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImageName

`func (o *PostImageMatting200Response) SetImageName(v string)`

SetImageName sets ImageName field to given value.

### HasImageName

`func (o *PostImageMatting200Response) HasImageName() bool`

HasImageName returns a boolean if a field has been set.

### GetMattingMs

`func (o *PostImageMatting200Response) GetMattingMs() float32`

GetMattingMs returns the MattingMs field if non-nil, zero value otherwise.

### GetMattingMsOk

`func (o *PostImageMatting200Response) GetMattingMsOk() (*float32, bool)`

GetMattingMsOk returns a tuple with the MattingMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMattingMs

`func (o *PostImageMatting200Response) SetMattingMs(v float32)`

SetMattingMs sets MattingMs field to given value.

### HasMattingMs

`func (o *PostImageMatting200Response) HasMattingMs() bool`

HasMattingMs returns a boolean if a field has been set.

### GetModel

`func (o *PostImageMatting200Response) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *PostImageMatting200Response) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *PostImageMatting200Response) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *PostImageMatting200Response) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetOutput

`func (o *PostImageMatting200Response) GetOutput() string`

GetOutput returns the Output field if non-nil, zero value otherwise.

### GetOutputOk

`func (o *PostImageMatting200Response) GetOutputOk() (*string, bool)`

GetOutputOk returns a tuple with the Output field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutput

`func (o *PostImageMatting200Response) SetOutput(v string)`

SetOutput sets Output field to given value.

### HasOutput

`func (o *PostImageMatting200Response) HasOutput() bool`

HasOutput returns a boolean if a field has been set.

### GetWidth

`func (o *PostImageMatting200Response) GetWidth() int32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *PostImageMatting200Response) GetWidthOk() (*int32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *PostImageMatting200Response) SetWidth(v int32)`

SetWidth sets Width field to given value.

### HasWidth

`func (o *PostImageMatting200Response) HasWidth() bool`

HasWidth returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


