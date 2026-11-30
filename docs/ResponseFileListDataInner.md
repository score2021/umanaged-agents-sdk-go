# ResponseFileListDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Type** | **string** |  | 
**Filename** | **string** |  | 
**MimeType** | **string** |  | 
**SizeBytes** | **int64** |  | 
**Sha256** | **string** |  | 
**OwnKey** | **bool** |  | 
**SessionId** | **NullableString** |  | 
**Origin** | **string** |  | 
**InputEventId** | **NullableString** |  | 
**Downloadable** | **bool** |  | 
**CreatedBy** | **string** |  | 
**CreatedAt** | **string** |  | 
**ExpiresAt** | **NullableString** |  | 
**Export** | Pointer to [**ResponseFileListDataInnerExport**](ResponseFileListDataInnerExport.md) |  | [optional] 
**Import** | Pointer to [**ResponseFileListDataInnerImport**](ResponseFileListDataInnerImport.md) |  | [optional] 

## Methods

### NewResponseFileListDataInner

`func NewResponseFileListDataInner(id string, type_ string, filename string, mimeType string, sizeBytes int64, sha256 string, ownKey bool, sessionId NullableString, origin string, inputEventId NullableString, downloadable bool, createdBy string, createdAt string, expiresAt NullableString, ) *ResponseFileListDataInner`

NewResponseFileListDataInner instantiates a new ResponseFileListDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseFileListDataInnerWithDefaults

`func NewResponseFileListDataInnerWithDefaults() *ResponseFileListDataInner`

NewResponseFileListDataInnerWithDefaults instantiates a new ResponseFileListDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseFileListDataInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseFileListDataInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseFileListDataInner) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ResponseFileListDataInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseFileListDataInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseFileListDataInner) SetType(v string)`

SetType sets Type field to given value.


### GetFilename

`func (o *ResponseFileListDataInner) GetFilename() string`

GetFilename returns the Filename field if non-nil, zero value otherwise.

### GetFilenameOk

`func (o *ResponseFileListDataInner) GetFilenameOk() (*string, bool)`

GetFilenameOk returns a tuple with the Filename field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilename

`func (o *ResponseFileListDataInner) SetFilename(v string)`

SetFilename sets Filename field to given value.


### GetMimeType

`func (o *ResponseFileListDataInner) GetMimeType() string`

GetMimeType returns the MimeType field if non-nil, zero value otherwise.

### GetMimeTypeOk

`func (o *ResponseFileListDataInner) GetMimeTypeOk() (*string, bool)`

GetMimeTypeOk returns a tuple with the MimeType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMimeType

`func (o *ResponseFileListDataInner) SetMimeType(v string)`

SetMimeType sets MimeType field to given value.


### GetSizeBytes

`func (o *ResponseFileListDataInner) GetSizeBytes() int64`

GetSizeBytes returns the SizeBytes field if non-nil, zero value otherwise.

### GetSizeBytesOk

`func (o *ResponseFileListDataInner) GetSizeBytesOk() (*int64, bool)`

GetSizeBytesOk returns a tuple with the SizeBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSizeBytes

`func (o *ResponseFileListDataInner) SetSizeBytes(v int64)`

SetSizeBytes sets SizeBytes field to given value.


### GetSha256

`func (o *ResponseFileListDataInner) GetSha256() string`

GetSha256 returns the Sha256 field if non-nil, zero value otherwise.

### GetSha256Ok

`func (o *ResponseFileListDataInner) GetSha256Ok() (*string, bool)`

GetSha256Ok returns a tuple with the Sha256 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSha256

`func (o *ResponseFileListDataInner) SetSha256(v string)`

SetSha256 sets Sha256 field to given value.


### GetOwnKey

`func (o *ResponseFileListDataInner) GetOwnKey() bool`

GetOwnKey returns the OwnKey field if non-nil, zero value otherwise.

### GetOwnKeyOk

`func (o *ResponseFileListDataInner) GetOwnKeyOk() (*bool, bool)`

GetOwnKeyOk returns a tuple with the OwnKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwnKey

`func (o *ResponseFileListDataInner) SetOwnKey(v bool)`

SetOwnKey sets OwnKey field to given value.


### GetSessionId

`func (o *ResponseFileListDataInner) GetSessionId() string`

GetSessionId returns the SessionId field if non-nil, zero value otherwise.

### GetSessionIdOk

`func (o *ResponseFileListDataInner) GetSessionIdOk() (*string, bool)`

GetSessionIdOk returns a tuple with the SessionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionId

`func (o *ResponseFileListDataInner) SetSessionId(v string)`

SetSessionId sets SessionId field to given value.


### SetSessionIdNil

`func (o *ResponseFileListDataInner) SetSessionIdNil(b bool)`

 SetSessionIdNil sets the value for SessionId to be an explicit nil

### UnsetSessionId
`func (o *ResponseFileListDataInner) UnsetSessionId()`

UnsetSessionId ensures that no value is present for SessionId, not even an explicit nil
### GetOrigin

`func (o *ResponseFileListDataInner) GetOrigin() string`

GetOrigin returns the Origin field if non-nil, zero value otherwise.

### GetOriginOk

`func (o *ResponseFileListDataInner) GetOriginOk() (*string, bool)`

GetOriginOk returns a tuple with the Origin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrigin

`func (o *ResponseFileListDataInner) SetOrigin(v string)`

SetOrigin sets Origin field to given value.


### GetInputEventId

`func (o *ResponseFileListDataInner) GetInputEventId() string`

GetInputEventId returns the InputEventId field if non-nil, zero value otherwise.

### GetInputEventIdOk

`func (o *ResponseFileListDataInner) GetInputEventIdOk() (*string, bool)`

GetInputEventIdOk returns a tuple with the InputEventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInputEventId

`func (o *ResponseFileListDataInner) SetInputEventId(v string)`

SetInputEventId sets InputEventId field to given value.


### SetInputEventIdNil

`func (o *ResponseFileListDataInner) SetInputEventIdNil(b bool)`

 SetInputEventIdNil sets the value for InputEventId to be an explicit nil

### UnsetInputEventId
`func (o *ResponseFileListDataInner) UnsetInputEventId()`

UnsetInputEventId ensures that no value is present for InputEventId, not even an explicit nil
### GetDownloadable

`func (o *ResponseFileListDataInner) GetDownloadable() bool`

GetDownloadable returns the Downloadable field if non-nil, zero value otherwise.

### GetDownloadableOk

`func (o *ResponseFileListDataInner) GetDownloadableOk() (*bool, bool)`

GetDownloadableOk returns a tuple with the Downloadable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadable

`func (o *ResponseFileListDataInner) SetDownloadable(v bool)`

SetDownloadable sets Downloadable field to given value.


### GetCreatedBy

`func (o *ResponseFileListDataInner) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *ResponseFileListDataInner) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *ResponseFileListDataInner) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.


### GetCreatedAt

`func (o *ResponseFileListDataInner) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseFileListDataInner) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseFileListDataInner) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetExpiresAt

`func (o *ResponseFileListDataInner) GetExpiresAt() string`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *ResponseFileListDataInner) GetExpiresAtOk() (*string, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *ResponseFileListDataInner) SetExpiresAt(v string)`

SetExpiresAt sets ExpiresAt field to given value.


### SetExpiresAtNil

`func (o *ResponseFileListDataInner) SetExpiresAtNil(b bool)`

 SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil

### UnsetExpiresAt
`func (o *ResponseFileListDataInner) UnsetExpiresAt()`

UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil
### GetExport

`func (o *ResponseFileListDataInner) GetExport() ResponseFileListDataInnerExport`

GetExport returns the Export field if non-nil, zero value otherwise.

### GetExportOk

`func (o *ResponseFileListDataInner) GetExportOk() (*ResponseFileListDataInnerExport, bool)`

GetExportOk returns a tuple with the Export field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExport

`func (o *ResponseFileListDataInner) SetExport(v ResponseFileListDataInnerExport)`

SetExport sets Export field to given value.

### HasExport

`func (o *ResponseFileListDataInner) HasExport() bool`

HasExport returns a boolean if a field has been set.

### GetImport

`func (o *ResponseFileListDataInner) GetImport() ResponseFileListDataInnerImport`

GetImport returns the Import field if non-nil, zero value otherwise.

### GetImportOk

`func (o *ResponseFileListDataInner) GetImportOk() (*ResponseFileListDataInnerImport, bool)`

GetImportOk returns a tuple with the Import field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImport

`func (o *ResponseFileListDataInner) SetImport(v ResponseFileListDataInnerImport)`

SetImport sets Import field to given value.

### HasImport

`func (o *ResponseFileListDataInner) HasImport() bool`

HasImport returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


