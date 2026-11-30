# ResponseUploadPartsInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PartNumber** | **int64** |  | 
**SizeBytes** | **int64** |  | 
**Sha256** | **string** |  | 

## Methods

### NewResponseUploadPartsInner

`func NewResponseUploadPartsInner(partNumber int64, sizeBytes int64, sha256 string, ) *ResponseUploadPartsInner`

NewResponseUploadPartsInner instantiates a new ResponseUploadPartsInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseUploadPartsInnerWithDefaults

`func NewResponseUploadPartsInnerWithDefaults() *ResponseUploadPartsInner`

NewResponseUploadPartsInnerWithDefaults instantiates a new ResponseUploadPartsInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPartNumber

`func (o *ResponseUploadPartsInner) GetPartNumber() int64`

GetPartNumber returns the PartNumber field if non-nil, zero value otherwise.

### GetPartNumberOk

`func (o *ResponseUploadPartsInner) GetPartNumberOk() (*int64, bool)`

GetPartNumberOk returns a tuple with the PartNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartNumber

`func (o *ResponseUploadPartsInner) SetPartNumber(v int64)`

SetPartNumber sets PartNumber field to given value.


### GetSizeBytes

`func (o *ResponseUploadPartsInner) GetSizeBytes() int64`

GetSizeBytes returns the SizeBytes field if non-nil, zero value otherwise.

### GetSizeBytesOk

`func (o *ResponseUploadPartsInner) GetSizeBytesOk() (*int64, bool)`

GetSizeBytesOk returns a tuple with the SizeBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizeBytes

`func (o *ResponseUploadPartsInner) SetSizeBytes(v int64)`

SetSizeBytes sets SizeBytes field to given value.


### GetSha256

`func (o *ResponseUploadPartsInner) GetSha256() string`

GetSha256 returns the Sha256 field if non-nil, zero value otherwise.

### GetSha256Ok

`func (o *ResponseUploadPartsInner) GetSha256Ok() (*string, bool)`

GetSha256Ok returns a tuple with the Sha256 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSha256

`func (o *ResponseUploadPartsInner) SetSha256(v string)`

SetSha256 sets Sha256 field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


