# ResponseStorageBinding

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** |  | 
**Type** | **string** |  | 
**Name** | **string** |  | 
**Endpoint** | **string** |  | 
**Bucket** | **string** |  | 
**Prefix** | **string** |  | 
**Purpose** | **string** |  | 
**CreatedAt** | **string** |  | 
**References** | Pointer to [**ResponseStorageBindingListDataInnerReferences**](ResponseStorageBindingListDataInnerReferences.md) |  | [optional] 
**Capabilities** | [**NullableResponseStorageBindingListDataInnerCapabilities**](ResponseStorageBindingListDataInnerCapabilities.md) |  | 
**VerifiedAt** | **NullableString** |  | 

## Methods

### NewResponseStorageBinding

`func NewResponseStorageBinding(id string, type_ string, name string, endpoint string, bucket string, prefix string, purpose string, createdAt string, capabilities NullableResponseStorageBindingListDataInnerCapabilities, verifiedAt NullableString, ) *ResponseStorageBinding`

NewResponseStorageBinding instantiates a new ResponseStorageBinding object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseStorageBindingWithDefaults

`func NewResponseStorageBindingWithDefaults() *ResponseStorageBinding`

NewResponseStorageBindingWithDefaults instantiates a new ResponseStorageBinding object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ResponseStorageBinding) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ResponseStorageBinding) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ResponseStorageBinding) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *ResponseStorageBinding) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ResponseStorageBinding) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ResponseStorageBinding) SetType(v string)`

SetType sets Type field to given value.


### GetName

`func (o *ResponseStorageBinding) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ResponseStorageBinding) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ResponseStorageBinding) SetName(v string)`

SetName sets Name field to given value.


### GetEndpoint

`func (o *ResponseStorageBinding) GetEndpoint() string`

GetEndpoint returns the Endpoint field if non-nil, zero value otherwise.

### GetEndpointOk

`func (o *ResponseStorageBinding) GetEndpointOk() (*string, bool)`

GetEndpointOk returns a tuple with the Endpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpoint

`func (o *ResponseStorageBinding) SetEndpoint(v string)`

SetEndpoint sets Endpoint field to given value.


### GetBucket

`func (o *ResponseStorageBinding) GetBucket() string`

GetBucket returns the Bucket field if non-nil, zero value otherwise.

### GetBucketOk

`func (o *ResponseStorageBinding) GetBucketOk() (*string, bool)`

GetBucketOk returns a tuple with the Bucket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucket

`func (o *ResponseStorageBinding) SetBucket(v string)`

SetBucket sets Bucket field to given value.


### GetPrefix

`func (o *ResponseStorageBinding) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *ResponseStorageBinding) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *ResponseStorageBinding) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.


### GetPurpose

`func (o *ResponseStorageBinding) GetPurpose() string`

GetPurpose returns the Purpose field if non-nil, zero value otherwise.

### GetPurposeOk

`func (o *ResponseStorageBinding) GetPurposeOk() (*string, bool)`

GetPurposeOk returns a tuple with the Purpose field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurpose

`func (o *ResponseStorageBinding) SetPurpose(v string)`

SetPurpose sets Purpose field to given value.


### GetCreatedAt

`func (o *ResponseStorageBinding) GetCreatedAt() string`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *ResponseStorageBinding) GetCreatedAtOk() (*string, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *ResponseStorageBinding) SetCreatedAt(v string)`

SetCreatedAt sets CreatedAt field to given value.


### GetReferences

`func (o *ResponseStorageBinding) GetReferences() ResponseStorageBindingListDataInnerReferences`

GetReferences returns the References field if non-nil, zero value otherwise.

### GetReferencesOk

`func (o *ResponseStorageBinding) GetReferencesOk() (*ResponseStorageBindingListDataInnerReferences, bool)`

GetReferencesOk returns a tuple with the References field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferences

`func (o *ResponseStorageBinding) SetReferences(v ResponseStorageBindingListDataInnerReferences)`

SetReferences sets References field to given value.

### HasReferences

`func (o *ResponseStorageBinding) HasReferences() bool`

HasReferences returns a boolean if a field has been set.

### GetCapabilities

`func (o *ResponseStorageBinding) GetCapabilities() ResponseStorageBindingListDataInnerCapabilities`

GetCapabilities returns the Capabilities field if non-nil, zero value otherwise.

### GetCapabilitiesOk

`func (o *ResponseStorageBinding) GetCapabilitiesOk() (*ResponseStorageBindingListDataInnerCapabilities, bool)`

GetCapabilitiesOk returns a tuple with the Capabilities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCapabilities

`func (o *ResponseStorageBinding) SetCapabilities(v ResponseStorageBindingListDataInnerCapabilities)`

SetCapabilities sets Capabilities field to given value.


### SetCapabilitiesNil

`func (o *ResponseStorageBinding) SetCapabilitiesNil(b bool)`

 SetCapabilitiesNil sets the value for Capabilities to be an explicit nil

### UnsetCapabilities
`func (o *ResponseStorageBinding) UnsetCapabilities()`

UnsetCapabilities ensures that no value is present for Capabilities, not even an explicit nil
### GetVerifiedAt

`func (o *ResponseStorageBinding) GetVerifiedAt() string`

GetVerifiedAt returns the VerifiedAt field if non-nil, zero value otherwise.

### GetVerifiedAtOk

`func (o *ResponseStorageBinding) GetVerifiedAtOk() (*string, bool)`

GetVerifiedAtOk returns a tuple with the VerifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifiedAt

`func (o *ResponseStorageBinding) SetVerifiedAt(v string)`

SetVerifiedAt sets VerifiedAt field to given value.


### SetVerifiedAtNil

`func (o *ResponseStorageBinding) SetVerifiedAtNil(b bool)`

 SetVerifiedAtNil sets the value for VerifiedAt to be an explicit nil

### UnsetVerifiedAt
`func (o *ResponseStorageBinding) UnsetVerifiedAt()`

UnsetVerifiedAt ensures that no value is present for VerifiedAt, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


