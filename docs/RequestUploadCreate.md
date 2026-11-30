# RequestUploadCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Filename** | **string** |  | 
**SizeBytes** | **int64** |  | 
**Sha256** | Pointer to **string** |  | [optional] 
**ExpiresInSeconds** | Pointer to **int64** |  | [optional] 

## Methods

### NewRequestUploadCreate

`func NewRequestUploadCreate(filename string, sizeBytes int64, ) *RequestUploadCreate`

NewRequestUploadCreate instantiates a new RequestUploadCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRequestUploadCreateWithDefaults

`func NewRequestUploadCreateWithDefaults() *RequestUploadCreate`

NewRequestUploadCreateWithDefaults instantiates a new RequestUploadCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilename

`func (o *RequestUploadCreate) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *RequestUploadCreate) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *RequestUploadCreate) SetFilename(v string)`

SetFilename sets Filename field to given value.


### GetSizeBytes

`func (o *RequestUploadCreate) GetSizeBytes() int64`

GetSizeBytes returns the SizeBytes field if non-nil, zero value otherwise.

### GetSizeBytesOk

`func (o *RequestUploadCreate) GetSizeBytesOk() (*int64, bool)`

GetSizeBytesOk returns a tuple with the SizeBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizeBytes

`func (o *RequestUploadCreate) SetSizeBytes(v int64)`

SetSizeBytes sets SizeBytes field to given value.


### GetSha256

`func (o *RequestUploadCreate) GetSha256() string`

GetSha256 returns the Sha256 field if non-nil, zero value otherwise.

### GetSha256Ok

`func (o *RequestUploadCreate) GetSha256Ok() (*string, bool)`

GetSha256Ok returns a tuple with the Sha256 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSha256

`func (o *RequestUploadCreate) SetSha256(v string)`

SetSha256 sets Sha256 field to given value.

### HasSha256

`func (o *RequestUploadCreate) HasSha256() bool`

HasSha256 returns a boolean if a field has been set.

### GetExpiresInSeconds

`func (o *RequestUploadCreate) GetExpiresInSeconds() int64`

GetExpiresInSeconds returns the ExpiresInSeconds field if non-nil, zero value otherwise.

### GetExpiresInSecondsOk

`func (o *RequestUploadCreate) GetExpiresInSecondsOk() (*int64, bool)`

GetExpiresInSecondsOk returns a tuple with the ExpiresInSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresInSeconds

`func (o *RequestUploadCreate) SetExpiresInSeconds(v int64)`

SetExpiresInSeconds sets ExpiresInSeconds field to given value.

### HasExpiresInSeconds

`func (o *RequestUploadCreate) HasExpiresInSeconds() bool`

HasExpiresInSeconds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


