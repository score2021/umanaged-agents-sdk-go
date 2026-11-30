# ResponseUploadPart

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PartNumber** | **int64** |  | 
**SizeBytes** | **int64** |  | 
**Sha256** | **string** |  | 

## Methods

### NewResponseUploadPart

`func NewResponseUploadPart(partNumber int64, sizeBytes int64, sha256 string, ) *ResponseUploadPart`

NewResponseUploadPart instantiates a new ResponseUploadPart object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseUploadPartWithDefaults

`func NewResponseUploadPartWithDefaults() *ResponseUploadPart`

NewResponseUploadPartWithDefaults instantiates a new ResponseUploadPart object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPartNumber

`func (o *ResponseUploadPart) GetPartNumber() int64`

GetPartNumber returns the PartNumber field if non-nil, zero value otherwise.

### GetPartNumberOk

`func (o *ResponseUploadPart) GetPartNumberOk() (*int64, bool)`

GetPartNumberOk returns a tuple with the PartNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartNumber

`func (o *ResponseUploadPart) SetPartNumber(v int64)`

SetPartNumber sets PartNumber field to given value.


### GetSizeBytes

`func (o *ResponseUploadPart) GetSizeBytes() int64`

GetSizeBytes returns the SizeBytes field if non-nil, zero value otherwise.

### GetSizeBytesOk

`func (o *ResponseUploadPart) GetSizeBytesOk() (*int64, bool)`

GetSizeBytesOk returns a tuple with the SizeBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizeBytes

`func (o *ResponseUploadPart) SetSizeBytes(v int64)`

SetSizeBytes sets SizeBytes field to given value.


### GetSha256

`func (o *ResponseUploadPart) GetSha256() string`

GetSha256 returns the Sha256 field if non-nil, zero value otherwise.

### GetSha256Ok

`func (o *ResponseUploadPart) GetSha256Ok() (*string, bool)`

GetSha256Ok returns a tuple with the Sha256 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSha256

`func (o *ResponseUploadPart) SetSha256(v string)`

SetSha256 sets Sha256 field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


