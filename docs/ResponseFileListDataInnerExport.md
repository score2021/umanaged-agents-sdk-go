# ResponseFileListDataInnerExport

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**State** | **string** |  | 
**Target** | [**ResponseFileListDataInnerExportTarget**](ResponseFileListDataInnerExportTarget.md) |  | 
**Error** | Pointer to **string** |  | [optional] 
**ExportedAt** | **NullableString** |  | 

## Methods

### NewResponseFileListDataInnerExport

`func NewResponseFileListDataInnerExport(state string, target ResponseFileListDataInnerExportTarget, exportedAt NullableString, ) *ResponseFileListDataInnerExport`

NewResponseFileListDataInnerExport instantiates a new ResponseFileListDataInnerExport object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseFileListDataInnerExportWithDefaults

`func NewResponseFileListDataInnerExportWithDefaults() *ResponseFileListDataInnerExport`

NewResponseFileListDataInnerExportWithDefaults instantiates a new ResponseFileListDataInnerExport object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetState

`func (o *ResponseFileListDataInnerExport) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *ResponseFileListDataInnerExport) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *ResponseFileListDataInnerExport) SetState(v string)`

SetState sets State field to given value.


### GetTarget

`func (o *ResponseFileListDataInnerExport) GetTarget() ResponseFileListDataInnerExportTarget`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *ResponseFileListDataInnerExport) GetTargetOk() (*ResponseFileListDataInnerExportTarget, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *ResponseFileListDataInnerExport) SetTarget(v ResponseFileListDataInnerExportTarget)`

SetTarget sets Target field to given value.


### GetError

`func (o *ResponseFileListDataInnerExport) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *ResponseFileListDataInnerExport) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *ResponseFileListDataInnerExport) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *ResponseFileListDataInnerExport) HasError() bool`

HasError returns a boolean if a field has been set.

### GetExportedAt

`func (o *ResponseFileListDataInnerExport) GetExportedAt() string`

GetExportedAt returns the ExportedAt field if non-nil, zero value otherwise.

### GetExportedAtOk

`func (o *ResponseFileListDataInnerExport) GetExportedAtOk() (*string, bool)`

GetExportedAtOk returns a tuple with the ExportedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExportedAt

`func (o *ResponseFileListDataInnerExport) SetExportedAt(v string)`

SetExportedAt sets ExportedAt field to given value.


### SetExportedAtNil

`func (o *ResponseFileListDataInnerExport) SetExportedAtNil(b bool)`

 SetExportedAtNil sets the value for ExportedAt to be an explicit nil

### UnsetExportedAt
`func (o *ResponseFileListDataInnerExport) UnsetExportedAt()`

UnsetExportedAt ensures that no value is present for ExportedAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


