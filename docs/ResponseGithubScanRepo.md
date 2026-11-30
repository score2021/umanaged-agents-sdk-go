# ResponseGithubScanRepo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Owner** | **string** |  | 
**Repo** | **string** |  | 
**Ref** | **NullableString** |  | 
**CommitSha** | **string** |  | 
**Path** | **string** |  | 
**HtmlUrl** | **string** |  | 

## Methods

### NewResponseGithubScanRepo

`func NewResponseGithubScanRepo(owner string, repo string, ref NullableString, commitSha string, path string, htmlUrl string, ) *ResponseGithubScanRepo`

NewResponseGithubScanRepo instantiates a new ResponseGithubScanRepo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewResponseGithubScanRepoWithDefaults

`func NewResponseGithubScanRepoWithDefaults() *ResponseGithubScanRepo`

NewResponseGithubScanRepoWithDefaults instantiates a new ResponseGithubScanRepo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOwner

`func (o *ResponseGithubScanRepo) GetOwner() string`

GetOwner returns the Owner field if non-nil, zero value otherwise.

### GetOwnerOk

`func (o *ResponseGithubScanRepo) GetOwnerOk() (*string, bool)`

GetOwnerOk returns a tuple with the Owner field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOwner

`func (o *ResponseGithubScanRepo) SetOwner(v string)`

SetOwner sets Owner field to given value.


### GetRepo

`func (o *ResponseGithubScanRepo) GetRepo() string`

GetRepo returns the Repo field if non-nil, zero value otherwise.

### GetRepoOk

`func (o *ResponseGithubScanRepo) GetRepoOk() (*string, bool)`

GetRepoOk returns a tuple with the Repo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepo

`func (o *ResponseGithubScanRepo) SetRepo(v string)`

SetRepo sets Repo field to given value.


### GetRef

`func (o *ResponseGithubScanRepo) GetRef() string`

GetRef returns the Ref field if non-nil, zero value otherwise.

### GetRefOk

`func (o *ResponseGithubScanRepo) GetRefOk() (*string, bool)`

GetRefOk returns a tuple with the Ref field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRef

`func (o *ResponseGithubScanRepo) SetRef(v string)`

SetRef sets Ref field to given value.


### SetRefNil

`func (o *ResponseGithubScanRepo) SetRefNil(b bool)`

 SetRefNil sets the value for Ref to be an explicit nil

### UnsetRef
`func (o *ResponseGithubScanRepo) UnsetRef()`

UnsetRef ensures that no value is present for Ref, not even an explicit nil
### GetCommitSha

`func (o *ResponseGithubScanRepo) GetCommitSha() string`

GetCommitSha returns the CommitSha field if non-nil, zero value otherwise.

### GetCommitShaOk

`func (o *ResponseGithubScanRepo) GetCommitShaOk() (*string, bool)`

GetCommitShaOk returns a tuple with the CommitSha field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommitSha

`func (o *ResponseGithubScanRepo) SetCommitSha(v string)`

SetCommitSha sets CommitSha field to given value.


### GetPath

`func (o *ResponseGithubScanRepo) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *ResponseGithubScanRepo) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *ResponseGithubScanRepo) SetPath(v string)`

SetPath sets Path field to given value.


### GetHtmlUrl

`func (o *ResponseGithubScanRepo) GetHtmlUrl() string`

GetHtmlUrl returns the HtmlUrl field if non-nil, zero value otherwise.

### GetHtmlUrlOk

`func (o *ResponseGithubScanRepo) GetHtmlUrlOk() (*string, bool)`

GetHtmlUrlOk returns a tuple with the HtmlUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHtmlUrl

`func (o *ResponseGithubScanRepo) SetHtmlUrl(v string)`

SetHtmlUrl sets HtmlUrl field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


