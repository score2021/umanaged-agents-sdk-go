# ResponseEnvironment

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

### NewResponseEnvironment

`func NewResponseEnvironment(id string, name string, config ResponseEnvironmentListDataInnerConfig, isBase bool, available bool, createdBy NullableString, sessionCount int64, createdAt string, updatedAt string, ) *ResponseEnvironment`

NewResponseEnvironment instantiates a new ResponseEnvironment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseEnvironmentWithDefaults

`func NewResponseEnvironmentWithDefaults() *ResponseEnvironment`

NewResponseEnvironmentWithDefaults instantiates a new ResponseEnvironment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseEnvironment) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseEnvironment) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseEnvironment) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *ResponseEnvironment) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ResponseEnvironment) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ResponseEnvironment) SetName(v string)`

SetName sets Name field to given value.


### GetConfig

`func (o *ResponseEnvironment) GetConfig() ResponseEnvironmentListDataInnerConfig`

GetConfig returns the Config field if non-nil, zero value otherwise.

### GetConfigOk

`func (o *ResponseEnvironment) GetConfigOk() (*ResponseEnvironmentListDataInnerConfig, bool)`

GetConfigOk returns a tuple with the Config field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfig

`func (o *ResponseEnvironment) SetConfig(v ResponseEnvironmentListDataInnerConfig)`

SetConfig sets Config field to given value.


### GetIsBase

`func (o *ResponseEnvironment) GetIsBase() bool`

GetIsBase returns the IsBase field if non-nil, zero value otherwise.

### GetIsBaseOk

`func (o *ResponseEnvironment) GetIsBaseOk() (*bool, bool)`

GetIsBaseOk returns a tuple with the IsBase field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsBase

`func (o *ResponseEnvironment) SetIsBase(v bool)`

SetIsBase sets IsBase field to given value.


### GetScript

`func (o *ResponseEnvironment) GetScript() string`

GetScript returns the Script field if non-nil, zero value otherwise.

### GetScriptOk

`func (o *ResponseEnvironment) GetScriptOk() (*string, bool)`

GetScriptOk returns a tuple with the Script field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScript

`func (o *ResponseEnvironment) SetScript(v string)`

SetScript sets Script field to given value.

### HasScript

`func (o *ResponseEnvironment) HasScript() bool`

HasScript returns a boolean if a field has been set.

### GetBaseEnvironmentId

`func (o *ResponseEnvironment) GetBaseEnvironmentId() string`

GetBaseEnvironmentId returns the BaseEnvironmentId field if non-nil, zero value otherwise.

### GetBaseEnvironmentIdOk

`func (o *ResponseEnvironment) GetBaseEnvironmentIdOk() (*string, bool)`

GetBaseEnvironmentIdOk returns a tuple with the BaseEnvironmentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBaseEnvironmentId

`func (o *ResponseEnvironment) SetBaseEnvironmentId(v string)`

SetBaseEnvironmentId sets BaseEnvironmentId field to given value.

### HasBaseEnvironmentId

`func (o *ResponseEnvironment) HasBaseEnvironmentId() bool`

HasBaseEnvironmentId returns a boolean if a field has been set.

### SetBaseEnvironmentIdNil

`func (o *ResponseEnvironment) SetBaseEnvironmentIdNil(b bool)`

 SetBaseEnvironmentIdNil sets the value for BaseEnvironmentId to be an explicit nil

### UnsetBaseEnvironmentId
`func (o *ResponseEnvironment) UnsetBaseEnvironmentId()`

UnsetBaseEnvironmentId ensures that no value is present for BaseEnvironmentId, not even an explicit nil
### GetArchivedAt

`func (o *ResponseEnvironment) GetArchivedAt() string`

GetArchivedAt returns the ArchivedAt field if non-nil, zero value otherwise.

### GetArchivedAtOk

`func (o *ResponseEnvironment) GetArchivedAtOk() (*string, bool)`

GetArchivedAtOk returns a tuple with the ArchivedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchivedAt

`func (o *ResponseEnvironment) SetArchivedAt(v string)`

SetArchivedAt sets ArchivedAt field to given value.

### HasArchivedAt

`func (o *ResponseEnvironment) HasArchivedAt() bool`

HasArchivedAt returns a boolean if a field has been set.

### SetArchivedAtNil

`func (o *ResponseEnvironment) SetArchivedAtNil(b bool)`

 SetArchivedAtNil sets the value for ArchivedAt to be an explicit nil

### UnsetArchivedAt
`func (o *ResponseEnvironment) UnsetArchivedAt()`

UnsetArchivedAt ensures that no value is present for ArchivedAt, not even an explicit nil
### GetAvailable

`func (o *ResponseEnvironment) GetAvailable() bool`

GetAvailable returns the Available field if non-nil, zero value otherwise.

### GetAvailableOk

`func (o *ResponseEnvironment) GetAvailableOk() (*bool, bool)`

GetAvailableOk returns a tuple with the Available field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailable

`func (o *ResponseEnvironment) SetAvailable(v bool)`

SetAvailable sets Available field to given value.


### GetUnavailableReason

`func (o *ResponseEnvironment) GetUnavailableReason() string`

GetUnavailableReason returns the UnavailableReason field if non-nil, zero value otherwise.

### GetUnavailableReasonOk

`func (o *ResponseEnvironment) GetUnavailableReasonOk() (*string, bool)`

GetUnavailableReasonOk returns a tuple with the UnavailableReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnavailableReason

`func (o *ResponseEnvironment) SetUnavailableReason(v string)`

SetUnavailableReason sets UnavailableReason field to given value.

### HasUnavailableReason

`func (o *ResponseEnvironment) HasUnavailableReason() bool`

HasUnavailableReason returns a boolean if a field has been set.

### GetCreatedBy

`func (o *ResponseEnvironment) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *ResponseEnvironment) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *ResponseEnvironment) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.


### SetCreatedByNil

`func (o *ResponseEnvironment) SetCreatedByNil(b bool)`

 SetCreatedByNil sets the value for CreatedBy to be an explicit nil

### UnsetCreatedBy
`func (o *ResponseEnvironment) UnsetCreatedBy()`

UnsetCreatedBy ensures that no value is present for CreatedBy, not even an explicit nil
### GetSessionCount

`func (o *ResponseEnvironment) GetSessionCount() int64`

GetSessionCount returns the SessionCount field if non-nil, zero value otherwise.

### GetSessionCountOk

`func (o *ResponseEnvironment) GetSessionCountOk() (*int64, bool)`

GetSessionCountOk returns a tuple with the SessionCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSessionCount

`func (o *ResponseEnvironment) SetSessionCount(v int64)`

SetSessionCount sets SessionCount field to given value.


### GetCreatedAt

`func (o *ResponseEnvironment) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseEnvironment) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseEnvironment) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *ResponseEnvironment) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ResponseEnvironment) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ResponseEnvironment) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


