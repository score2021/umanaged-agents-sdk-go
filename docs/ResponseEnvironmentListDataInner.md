# ResponseEnvironmentListDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Name** | **string** |  | 
**Config** | [**ResponseEnvironmentListDataInnerConfig**](ResponseEnvironmentListDataInnerConfig.md) |  | 
**IsBase** | **bool** |  | 
**Script** | Pointer to **string** |  | [optional] 
**BaseEnvironmentId** | Pointer to **NullableString** |  | [optional] 
**ArchivedAt** | Pointer to **NullableString** |  | [optional] 
**Available** | **bool** |  | 
**UnavailableReason** | Pointer to **string** |  | [optional] 
**CreatedBy** | **NullableString** |  | 
**SessionCount** | **int64** |  | 
**CreatedAt** | **string** |  | 
**UpdatedAt** | **string** |  | 

## Methods

### NewResponseEnvironmentListDataInner

`func NewResponseEnvironmentListDataInner(id string, name string, config ResponseEnvironmentListDataInnerConfig, isBase bool, available bool, createdBy NullableString, sessionCount int64, createdAt string, updatedAt string, ) *ResponseEnvironmentListDataInner`

NewResponseEnvironmentListDataInner instantiates a new ResponseEnvironmentListDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseEnvironmentListDataInnerWithDefaults

`func NewResponseEnvironmentListDataInnerWithDefaults() *ResponseEnvironmentListDataInner`

NewResponseEnvironmentListDataInnerWithDefaults instantiates a new ResponseEnvironmentListDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseEnvironmentListDataInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseEnvironmentListDataInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseEnvironmentListDataInner) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *ResponseEnvironmentListDataInner) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ResponseEnvironmentListDataInner) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ResponseEnvironmentListDataInner) SetName(v string)`

SetName sets Name field to given value.


### GetConfig

`func (o *ResponseEnvironmentListDataInner) GetConfig() ResponseEnvironmentListDataInnerConfig`

GetConfig returns the Config field if non-nil, zero value otherwise.

### GetConfigOk

`func (o *ResponseEnvironmentListDataInner) GetConfigOk() (*ResponseEnvironmentListDataInnerConfig, bool)`

GetConfigOk returns a tuple with the Config field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfig

`func (o *ResponseEnvironmentListDataInner) SetConfig(v ResponseEnvironmentListDataInnerConfig)`

SetConfig sets Config field to given value.


### GetIsBase

`func (o *ResponseEnvironmentListDataInner) GetIsBase() bool`

GetIsBase returns the IsBase field if non-nil, zero value otherwise.

### GetIsBaseOk

`func (o *ResponseEnvironmentListDataInner) GetIsBaseOk() (*bool, bool)`

GetIsBaseOk returns a tuple with the IsBase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsBase

`func (o *ResponseEnvironmentListDataInner) SetIsBase(v bool)`

SetIsBase sets IsBase field to given value.


### GetScript

`func (o *ResponseEnvironmentListDataInner) GetScript() string`

GetScript returns the Script field if non-nil, zero value otherwise.

### GetScriptOk

`func (o *ResponseEnvironmentListDataInner) GetScriptOk() (*string, bool)`

GetScriptOk returns a tuple with the Script field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScript

`func (o *ResponseEnvironmentListDataInner) SetScript(v string)`

SetScript sets Script field to given value.

### HasScript

`func (o *ResponseEnvironmentListDataInner) HasScript() bool`

HasScript returns a boolean if a field has been set.

### GetBaseEnvironmentId

`func (o *ResponseEnvironmentListDataInner) GetBaseEnvironmentId() string`

GetBaseEnvironmentId returns the BaseEnvironmentId field if non-nil, zero value otherwise.

### GetBaseEnvironmentIdOk

`func (o *ResponseEnvironmentListDataInner) GetBaseEnvironmentIdOk() (*string, bool)`

GetBaseEnvironmentIdOk returns a tuple with the BaseEnvironmentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseEnvironmentId

`func (o *ResponseEnvironmentListDataInner) SetBaseEnvironmentId(v string)`

SetBaseEnvironmentId sets BaseEnvironmentId field to given value.

### HasBaseEnvironmentId

`func (o *ResponseEnvironmentListDataInner) HasBaseEnvironmentId() bool`

HasBaseEnvironmentId returns a boolean if a field has been set.

### SetBaseEnvironmentIdNil

`func (o *ResponseEnvironmentListDataInner) SetBaseEnvironmentIdNil(b bool)`

 SetBaseEnvironmentIdNil sets the value for BaseEnvironmentId to be an explicit nil

### UnsetBaseEnvironmentId
`func (o *ResponseEnvironmentListDataInner) UnsetBaseEnvironmentId()`

UnsetBaseEnvironmentId ensures that no value is present for BaseEnvironmentId, not even an explicit nil
### GetArchivedAt

`func (o *ResponseEnvironmentListDataInner) GetArchivedAt() string`

GetArchivedAt returns the ArchivedAt field if non-nil, zero value otherwise.

### GetArchivedAtOk

`func (o *ResponseEnvironmentListDataInner) GetArchivedAtOk() (*string, bool)`

GetArchivedAtOk returns a tuple with the ArchivedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchivedAt

`func (o *ResponseEnvironmentListDataInner) SetArchivedAt(v string)`

SetArchivedAt sets ArchivedAt field to given value.

### HasArchivedAt

`func (o *ResponseEnvironmentListDataInner) HasArchivedAt() bool`

HasArchivedAt returns a boolean if a field has been set.

### SetArchivedAtNil

`func (o *ResponseEnvironmentListDataInner) SetArchivedAtNil(b bool)`

 SetArchivedAtNil sets the value for ArchivedAt to be an explicit nil

### UnsetArchivedAt
`func (o *ResponseEnvironmentListDataInner) UnsetArchivedAt()`

UnsetArchivedAt ensures that no value is present for ArchivedAt, not even an explicit nil
### GetAvailable

`func (o *ResponseEnvironmentListDataInner) GetAvailable() bool`

GetAvailable returns the Available field if non-nil, zero value otherwise.

### GetAvailableOk

`func (o *ResponseEnvironmentListDataInner) GetAvailableOk() (*bool, bool)`

GetAvailableOk returns a tuple with the Available field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailable

`func (o *ResponseEnvironmentListDataInner) SetAvailable(v bool)`

SetAvailable sets Available field to given value.


### GetUnavailableReason

`func (o *ResponseEnvironmentListDataInner) GetUnavailableReason() string`

GetUnavailableReason returns the UnavailableReason field if non-nil, zero value otherwise.

### GetUnavailableReasonOk

`func (o *ResponseEnvironmentListDataInner) GetUnavailableReasonOk() (*string, bool)`

GetUnavailableReasonOk returns a tuple with the UnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnavailableReason

`func (o *ResponseEnvironmentListDataInner) SetUnavailableReason(v string)`

SetUnavailableReason sets UnavailableReason field to given value.

### HasUnavailableReason

`func (o *ResponseEnvironmentListDataInner) HasUnavailableReason() bool`

HasUnavailableReason returns a boolean if a field has been set.

### GetCreatedBy

`func (o *ResponseEnvironmentListDataInner) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *ResponseEnvironmentListDataInner) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *ResponseEnvironmentListDataInner) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.


### SetCreatedByNil

`func (o *ResponseEnvironmentListDataInner) SetCreatedByNil(b bool)`

 SetCreatedByNil sets the value for CreatedBy to be an explicit nil

### UnsetCreatedBy
`func (o *ResponseEnvironmentListDataInner) UnsetCreatedBy()`

UnsetCreatedBy ensures that no value is present for CreatedBy, not even an explicit nil
### GetSessionCount

`func (o *ResponseEnvironmentListDataInner) GetSessionCount() int64`

GetSessionCount returns the SessionCount field if non-nil, zero value otherwise.

### GetSessionCountOk

`func (o *ResponseEnvironmentListDataInner) GetSessionCountOk() (*int64, bool)`

GetSessionCountOk returns a tuple with the SessionCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionCount

`func (o *ResponseEnvironmentListDataInner) SetSessionCount(v int64)`

SetSessionCount sets SessionCount field to given value.


### GetCreatedAt

`func (o *ResponseEnvironmentListDataInner) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseEnvironmentListDataInner) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseEnvironmentListDataInner) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *ResponseEnvironmentListDataInner) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ResponseEnvironmentListDataInner) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ResponseEnvironmentListDataInner) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


