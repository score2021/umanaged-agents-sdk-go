# ResponseSessionListDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Type** | **string** |  | 
**Status** | **string** |  | 
**StopReason** | [**NullableResponseSessionListDataInnerStopReason**](ResponseSessionListDataInnerStopReason.md) |  | 
**Agent** | [**ResponseSessionListDataInnerAgent**](ResponseSessionListDataInnerAgent.md) |  | 
**EnvironmentId** | **string** |  | 
**Title** | **NullableString** |  | 
**Resources** | [**[]ResponseSessionListDataInnerResourcesInner**](ResponseSessionListDataInnerResourcesInner.md) |  | 
**VaultIds** | **[]string** |  | 
**CreatedBy** | **string** |  | 
**CreatedAt** | **string** |  | 
**UpdatedAt** | **string** |  | 
**ExpiresAt** | **NullableString** |  | 
**ArchivedAt** | **NullableString** |  | 
**ArchivedBy** | **NullableString** |  | 
**Environment** | Pointer to [**ResponseSessionListDataInnerEnvironment**](ResponseSessionListDataInnerEnvironment.md) |  | [optional] 

## Methods

### NewResponseSessionListDataInner

`func NewResponseSessionListDataInner(id string, type_ string, status string, stopReason NullableResponseSessionListDataInnerStopReason, agent ResponseSessionListDataInnerAgent, environmentId string, title NullableString, resources []ResponseSessionListDataInnerResourcesInner, vaultIds []string, createdBy string, createdAt string, updatedAt string, expiresAt NullableString, archivedAt NullableString, archivedBy NullableString, ) *ResponseSessionListDataInner`

NewResponseSessionListDataInner instantiates a new ResponseSessionListDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseSessionListDataInnerWithDefaults

`func NewResponseSessionListDataInnerWithDefaults() *ResponseSessionListDataInner`

NewResponseSessionListDataInnerWithDefaults instantiates a new ResponseSessionListDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseSessionListDataInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseSessionListDataInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseSessionListDataInner) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ResponseSessionListDataInner) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseSessionListDataInner) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseSessionListDataInner) SetType(v string)`

SetType sets Type field to given value.


### GetStatus

`func (o *ResponseSessionListDataInner) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ResponseSessionListDataInner) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ResponseSessionListDataInner) SetStatus(v string)`

SetStatus sets Status field to given value.


### GetStopReason

`func (o *ResponseSessionListDataInner) GetStopReason() ResponseSessionListDataInnerStopReason`

GetStopReason returns the StopReason field if non-nil, zero value otherwise.

### GetStopReasonOk

`func (o *ResponseSessionListDataInner) GetStopReasonOk() (*ResponseSessionListDataInnerStopReason, bool)`

GetStopReasonOk returns a tuple with the StopReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStopReason

`func (o *ResponseSessionListDataInner) SetStopReason(v ResponseSessionListDataInnerStopReason)`

SetStopReason sets StopReason field to given value.


### SetStopReasonNil

`func (o *ResponseSessionListDataInner) SetStopReasonNil(b bool)`

 SetStopReasonNil sets the value for StopReason to be an explicit nil

### UnsetStopReason
`func (o *ResponseSessionListDataInner) UnsetStopReason()`

UnsetStopReason ensures that no value is present for StopReason, not even an explicit nil
### GetAgent

`func (o *ResponseSessionListDataInner) GetAgent() ResponseSessionListDataInnerAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *ResponseSessionListDataInner) GetAgentOk() (*ResponseSessionListDataInnerAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *ResponseSessionListDataInner) SetAgent(v ResponseSessionListDataInnerAgent)`

SetAgent sets Agent field to given value.


### GetEnvironmentId

`func (o *ResponseSessionListDataInner) GetEnvironmentId() string`

GetEnvironmentId returns the EnvironmentId field if non-nil, zero value otherwise.

### GetEnvironmentIdOk

`func (o *ResponseSessionListDataInner) GetEnvironmentIdOk() (*string, bool)`

GetEnvironmentIdOk returns a tuple with the EnvironmentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvironmentId

`func (o *ResponseSessionListDataInner) SetEnvironmentId(v string)`

SetEnvironmentId sets EnvironmentId field to given value.


### GetTitle

`func (o *ResponseSessionListDataInner) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ResponseSessionListDataInner) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ResponseSessionListDataInner) SetTitle(v string)`

SetTitle sets Title field to given value.


### SetTitleNil

`func (o *ResponseSessionListDataInner) SetTitleNil(b bool)`

 SetTitleNil sets the value for Title to be an explicit nil

### UnsetTitle
`func (o *ResponseSessionListDataInner) UnsetTitle()`

UnsetTitle ensures that no value is present for Title, not even an explicit nil
### GetResources

`func (o *ResponseSessionListDataInner) GetResources() []ResponseSessionListDataInnerResourcesInner`

GetResources returns the Resources field if non-nil, zero value otherwise.

### GetResourcesOk

`func (o *ResponseSessionListDataInner) GetResourcesOk() (*[]ResponseSessionListDataInnerResourcesInner, bool)`

GetResourcesOk returns a tuple with the Resources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResources

`func (o *ResponseSessionListDataInner) SetResources(v []ResponseSessionListDataInnerResourcesInner)`

SetResources sets Resources field to given value.


### GetVaultIds

`func (o *ResponseSessionListDataInner) GetVaultIds() []string`

GetVaultIds returns the VaultIds field if non-nil, zero value otherwise.

### GetVaultIdsOk

`func (o *ResponseSessionListDataInner) GetVaultIdsOk() (*[]string, bool)`

GetVaultIdsOk returns a tuple with the VaultIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVaultIds

`func (o *ResponseSessionListDataInner) SetVaultIds(v []string)`

SetVaultIds sets VaultIds field to given value.


### GetCreatedBy

`func (o *ResponseSessionListDataInner) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *ResponseSessionListDataInner) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *ResponseSessionListDataInner) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.


### GetCreatedAt

`func (o *ResponseSessionListDataInner) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseSessionListDataInner) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseSessionListDataInner) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetUpdatedAt

`func (o *ResponseSessionListDataInner) GetUpdatedAt() string`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *ResponseSessionListDataInner) GetUpdatedAtOk() (*string, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *ResponseSessionListDataInner) SetUpdatedAt(v string)`

SetUpdatedAt sets UpdatedAt field to given value.


### GetExpiresAt

`func (o *ResponseSessionListDataInner) GetExpiresAt() string`

GetExpiresAt returns the ExpiresAt field if non-nil, zero value otherwise.

### GetExpiresAtOk

`func (o *ResponseSessionListDataInner) GetExpiresAtOk() (*string, bool)`

GetExpiresAtOk returns a tuple with the ExpiresAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAt

`func (o *ResponseSessionListDataInner) SetExpiresAt(v string)`

SetExpiresAt sets ExpiresAt field to given value.


### SetExpiresAtNil

`func (o *ResponseSessionListDataInner) SetExpiresAtNil(b bool)`

 SetExpiresAtNil sets the value for ExpiresAt to be an explicit nil

### UnsetExpiresAt
`func (o *ResponseSessionListDataInner) UnsetExpiresAt()`

UnsetExpiresAt ensures that no value is present for ExpiresAt, not even an explicit nil
### GetArchivedAt

`func (o *ResponseSessionListDataInner) GetArchivedAt() string`

GetArchivedAt returns the ArchivedAt field if non-nil, zero value otherwise.

### GetArchivedAtOk

`func (o *ResponseSessionListDataInner) GetArchivedAtOk() (*string, bool)`

GetArchivedAtOk returns a tuple with the ArchivedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchivedAt

`func (o *ResponseSessionListDataInner) SetArchivedAt(v string)`

SetArchivedAt sets ArchivedAt field to given value.


### SetArchivedAtNil

`func (o *ResponseSessionListDataInner) SetArchivedAtNil(b bool)`

 SetArchivedAtNil sets the value for ArchivedAt to be an explicit nil

### UnsetArchivedAt
`func (o *ResponseSessionListDataInner) UnsetArchivedAt()`

UnsetArchivedAt ensures that no value is present for ArchivedAt, not even an explicit nil
### GetArchivedBy

`func (o *ResponseSessionListDataInner) GetArchivedBy() string`

GetArchivedBy returns the ArchivedBy field if non-nil, zero value otherwise.

### GetArchivedByOk

`func (o *ResponseSessionListDataInner) GetArchivedByOk() (*string, bool)`

GetArchivedByOk returns a tuple with the ArchivedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetArchivedBy

`func (o *ResponseSessionListDataInner) SetArchivedBy(v string)`

SetArchivedBy sets ArchivedBy field to given value.


### SetArchivedByNil

`func (o *ResponseSessionListDataInner) SetArchivedByNil(b bool)`

 SetArchivedByNil sets the value for ArchivedBy to be an explicit nil

### UnsetArchivedBy
`func (o *ResponseSessionListDataInner) UnsetArchivedBy()`

UnsetArchivedBy ensures that no value is present for ArchivedBy, not even an explicit nil
### GetEnvironment

`func (o *ResponseSessionListDataInner) GetEnvironment() ResponseSessionListDataInnerEnvironment`

GetEnvironment returns the Environment field if non-nil, zero value otherwise.

### GetEnvironmentOk

`func (o *ResponseSessionListDataInner) GetEnvironmentOk() (*ResponseSessionListDataInnerEnvironment, bool)`

GetEnvironmentOk returns a tuple with the Environment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnvironment

`func (o *ResponseSessionListDataInner) SetEnvironment(v ResponseSessionListDataInnerEnvironment)`

SetEnvironment sets Environment field to given value.

### HasEnvironment

`func (o *ResponseSessionListDataInner) HasEnvironment() bool`

HasEnvironment returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


