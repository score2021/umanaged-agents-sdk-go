# ResponseUpload

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Type** | **string** |  | 
**Filename** | **string** |  | 
**MimeType** | **string** |  | 
**SizeBytes** | **int64** |  | 
**PartSize** | **int64** |  | 
**PartCount** | **int64** |  | 
**State** | **string** |  | 
**Sha256** | Pointer to **string** |  | [optional] 
**Parts** | [**[]ResponseUploadPartsInner**](ResponseUploadPartsInner.md) |  | 
**FileId** | **NullableString** |  | 
**CreatedAt** | **string** |  | 
**ExpiresAt** | **string** |  | 

## Methods

### NewResponseUpload

`func NewResponseUpload(id string, type_ string, filename string, mimeType string, sizeBytes int64, partSize int64, partCount int64, state string, parts []ResponseUploadPartsInner, fileId NullableString, createdAt string, expiresAt string, ) *ResponseUpload`

NewResponseUpload instantiates a new ResponseUpload object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseUploadWithDefaults

`func NewResponseUploadWithDefaults() *ResponseUpload`

NewResponseUploadWithDefaults instantiates a new ResponseUpload object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseUpload) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseUpload) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseUpload) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ResponseUpload) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseUpload) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseUpload) SetType(v string)`

SetType sets Type field to given value.


### GetFilename

`func (o *ResponseUpload) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *ResponseUpload) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *ResponseUpload) SetFilename(v string)`

SetFilename sets Filename field to given value.


### GetMimeType

`func (o *ResponseUpload) GetMimeType() string`

GetMimeType returns the MimeType field if non-nil, zero value otherwise.

### GetMimeTypeOk

`func (o *ResponseUpload) GetMimeTypeOk() (*string, bool)`

GetMimeTypeOk returns a tuple with the MimeType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMimeType

`func (o *ResponseUpload) SetMimeType(v string)`

SetMimeType sets MimeType field to given value.


### GetSizeBytes

`func (o *ResponseUpload) GetSizeBytes() int64`

GetSizeBytes returns the SizeBytes field if non-nil, zero value otherwise.

### GetSizeBytesOk

`func (o *ResponseUpload) GetSizeBytesOk() (*int64, bool)`

GetSizeBytesOk returns a tuple with the SizeBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizeBytes

`func (o *ResponseUpload) SetSizeBytes(v int64)`

SetSizeBytes sets SizeBytes field to given value.


### GetPartSize

`func (o *ResponseUpload) GetPartSize() int64`

GetPartSize returns the PartSize field if non-nil, zero value otherwise.

### GetPartSizeOk

`func (o *ResponseUpload) GetPartSizeOk() (*int64, bool)`

GetPartSizeOk returns a tuple with the PartSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartSize

`func (o *ResponseUpload) SetPartSize(v int64)`

SetPartSize sets PartSize field to given value.


### GetPartCount

`func (o *ResponseUpload) GetPartCount() int64`

GetPartCount returns the PartCount field if non-nil, zero value otherwise.

### GetPartCountOk

`func (o *ResponseUpload) GetPartCountOk() (*int64, bool)`

GetPartCountOk returns a tuple with the PartCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartCount

`func (o *ResponseUpload) SetPartCount(v int64)`

SetPartCount sets PartCount field to given value.


### GetState

`func (o *ResponseUpload) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ResponseUpload) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ResponseUpload) SetState(v string)`

SetState sets State field to given value.


### GetSha256

`func (o *ResponseUpload) GetSha256() string`

GetSha256 returns the Sha256 field if non-nil, zero value otherwise.

### GetSha256Ok

`func (o *ResponseUpload) GetSha256Ok() (*string, bool)`

GetSha256Ok returns a tuple with the Sha256 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSha256

`func (o *ResponseUpload) SetSha256(v string)`

SetSha256 sets Sha256 field to given value.

### HasSha256

`func (o *ResponseUpload) HasSha256() bool`

HasSha256 returns a boolean if a field has been set.

### GetParts

`func (o *ResponseUpload) GetParts() []ResponseUploadPartsInner`

GetParts returns the Parts field if non-nil, zero value otherwise.

### GetPartsOk

`func (o *ResponseUpload) GetPartsOk() (*[]ResponseUploadPartsInner, bool)`

GetPartsOk returns a tuple with the Parts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetParts

`func (o *ResponseUpload) SetParts(v []ResponseUploadPartsInner)`

SetParts sets Parts field to given value.


### GetFileId

`func (o *ResponseUpload) GetFileId() string`

GetFileId returns the FileId field if non-nil, zero value otherwise.

### GetFileIdOk

`func (o *ResponseUpload) GetFileIdOk() (*string, bool)`

GetFileIdOk returns a tuple with the FileId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileId

`func (o *ResponseUpload) SetFileId(v string)`

SetFileId sets FileId field to given value.


### SetFileIdNil

`func (o *ResponseUpload) SetFileIdNil(b bool)`

 SetFileIdNil sets the value for FileId to be an explicit nil

### UnsetFileId
`func (o *ResponseUpload) UnsetFileId()`

UnsetFileId ensures that no value is present for FileId, not even an explicit nil
### GetCreatedAt

`func (o *ResponseUpload) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseUpload) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseUpload) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetExpiresAt

`func (o *ResponseUpload) GetExpiresAt() string`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *ResponseUpload) GetExpiresAtOk() (*string, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *ResponseUpload) SetExpiresAt(v string)`

SetExpiresAt sets ExpiresAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


