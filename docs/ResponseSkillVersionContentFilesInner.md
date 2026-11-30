# ResponseSkillVersionContentFilesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Path** | **string** |  | 
**SizeBytes** | **int64** |  | 
**Encoding** | Pointer to **string** |  | [optional] 
**Content** | **NullableString** |  | 

## Methods

### NewResponseSkillVersionContentFilesInner

`func NewResponseSkillVersionContentFilesInner(path string, sizeBytes int64, content NullableString, ) *ResponseSkillVersionContentFilesInner`

NewResponseSkillVersionContentFilesInner instantiates a new ResponseSkillVersionContentFilesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSkillVersionContentFilesInnerWithDefaults

`func NewResponseSkillVersionContentFilesInnerWithDefaults() *ResponseSkillVersionContentFilesInner`

NewResponseSkillVersionContentFilesInnerWithDefaults instantiates a new ResponseSkillVersionContentFilesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPath

`func (o *ResponseSkillVersionContentFilesInner) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *ResponseSkillVersionContentFilesInner) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *ResponseSkillVersionContentFilesInner) SetPath(v string)`

SetPath sets Path field to given value.


### GetSizeBytes

`func (o *ResponseSkillVersionContentFilesInner) GetSizeBytes() int64`

GetSizeBytes returns the SizeBytes field if non-nil, zero value otherwise.

### GetSizeBytesOk

`func (o *ResponseSkillVersionContentFilesInner) GetSizeBytesOk() (*int64, bool)`

GetSizeBytesOk returns a tuple with the SizeBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizeBytes

`func (o *ResponseSkillVersionContentFilesInner) SetSizeBytes(v int64)`

SetSizeBytes sets SizeBytes field to given value.


### GetEncoding

`func (o *ResponseSkillVersionContentFilesInner) GetEncoding() string`

GetEncoding returns the Encoding field if non-nil, zero value otherwise.

### GetEncodingOk

`func (o *ResponseSkillVersionContentFilesInner) GetEncodingOk() (*string, bool)`

GetEncodingOk returns a tuple with the Encoding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEncoding

`func (o *ResponseSkillVersionContentFilesInner) SetEncoding(v string)`

SetEncoding sets Encoding field to given value.

### HasEncoding

`func (o *ResponseSkillVersionContentFilesInner) HasEncoding() bool`

HasEncoding returns a boolean if a field has been set.

### GetContent

`func (o *ResponseSkillVersionContentFilesInner) GetContent() string`

GetContent returns the Content field if non-nil, zero value otherwise.

### GetContentOk

`func (o *ResponseSkillVersionContentFilesInner) GetContentOk() (*string, bool)`

GetContentOk returns a tuple with the Content field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContent

`func (o *ResponseSkillVersionContentFilesInner) SetContent(v string)`

SetContent sets Content field to given value.


### SetContentNil

`func (o *ResponseSkillVersionContentFilesInner) SetContentNil(b bool)`

 SetContentNil sets the value for Content to be an explicit nil

### UnsetContent
`func (o *ResponseSkillVersionContentFilesInner) UnsetContent()`

UnsetContent ensures that no value is present for Content, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


