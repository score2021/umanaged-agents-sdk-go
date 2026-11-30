# RequestStorageBindingCreate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** |  | 
**Endpoint** | **string** |  | 
**Bucket** | **string** |  | 
**Prefix** | Pointer to **string** |  | [optional] 
**Purpose** | Pointer to **string** |  | [optional] 
**AccessKey** | **string** |  | 
**SecretKey** | **string** |  | 

## Methods

### NewRequestStorageBindingCreate

`func NewRequestStorageBindingCreate(name string, endpoint string, bucket string, accessKey string, secretKey string, ) *RequestStorageBindingCreate`

NewRequestStorageBindingCreate instantiates a new RequestStorageBindingCreate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRequestStorageBindingCreateWithDefaults

`func NewRequestStorageBindingCreateWithDefaults() *RequestStorageBindingCreate`

NewRequestStorageBindingCreateWithDefaults instantiates a new RequestStorageBindingCreate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *RequestStorageBindingCreate) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RequestStorageBindingCreate) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RequestStorageBindingCreate) SetName(v string)`

SetName sets Name field to given value.


### GetEndpoint

`func (o *RequestStorageBindingCreate) GetEndpoint() string`

GetEndpoint returns the Endpoint field if non-nil, zero value otherwise.

### GetEndpointOk

`func (o *RequestStorageBindingCreate) GetEndpointOk() (*string, bool)`

GetEndpointOk returns a tuple with the Endpoint field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpoint

`func (o *RequestStorageBindingCreate) SetEndpoint(v string)`

SetEndpoint sets Endpoint field to given value.


### GetBucket

`func (o *RequestStorageBindingCreate) GetBucket() string`

GetBucket returns the Bucket field if non-nil, zero value otherwise.

### GetBucketOk

`func (o *RequestStorageBindingCreate) GetBucketOk() (*string, bool)`

GetBucketOk returns a tuple with the Bucket field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBucket

`func (o *RequestStorageBindingCreate) SetBucket(v string)`

SetBucket sets Bucket field to given value.


### GetPrefix

`func (o *RequestStorageBindingCreate) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *RequestStorageBindingCreate) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *RequestStorageBindingCreate) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *RequestStorageBindingCreate) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.

### GetPurpose

`func (o *RequestStorageBindingCreate) GetPurpose() string`

GetPurpose returns the Purpose field if non-nil, zero value otherwise.

### GetPurposeOk

`func (o *RequestStorageBindingCreate) GetPurposeOk() (*string, bool)`

GetPurposeOk returns a tuple with the Purpose field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurpose

`func (o *RequestStorageBindingCreate) SetPurpose(v string)`

SetPurpose sets Purpose field to given value.

### HasPurpose

`func (o *RequestStorageBindingCreate) HasPurpose() bool`

HasPurpose returns a boolean if a field has been set.

### GetAccessKey

`func (o *RequestStorageBindingCreate) GetAccessKey() string`

GetAccessKey returns the AccessKey field if non-nil, zero value otherwise.

### GetAccessKeyOk

`func (o *RequestStorageBindingCreate) GetAccessKeyOk() (*string, bool)`

GetAccessKeyOk returns a tuple with the AccessKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccessKey

`func (o *RequestStorageBindingCreate) SetAccessKey(v string)`

SetAccessKey sets AccessKey field to given value.


### GetSecretKey

`func (o *RequestStorageBindingCreate) GetSecretKey() string`

GetSecretKey returns the SecretKey field if non-nil, zero value otherwise.

### GetSecretKeyOk

`func (o *RequestStorageBindingCreate) GetSecretKeyOk() (*string, bool)`

GetSecretKeyOk returns a tuple with the SecretKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecretKey

`func (o *RequestStorageBindingCreate) SetSecretKey(v string)`

SetSecretKey sets SecretKey field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


