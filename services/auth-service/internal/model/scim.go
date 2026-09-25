package model

// D165/D166 (Phase 13a): minimal RFC 7644 SCIM 2.0 resource shapes -- only
// the fields this platform's user/group model actually has something to map
// onto. Not a full SCIM schema implementation (no enterprise-user extension,
// no arbitrary custom attributes).

type SCIMName struct {
	Formatted string `json:"formatted,omitempty"`
}

type SCIMUserResource struct {
	Schemas  []string `json:"schemas"`
	ID       string   `json:"id"`
	UserName string   `json:"userName"`
	Name     SCIMName `json:"name,omitempty"`
	Active   bool     `json:"active"`
	Emails   []struct {
		Value   string `json:"value"`
		Primary bool   `json:"primary,omitempty"`
	} `json:"emails,omitempty"`
}

type SCIMGroupMemberRef struct {
	Value string `json:"value"`
}

type SCIMGroupResource struct {
	Schemas     []string             `json:"schemas"`
	ID          string               `json:"id"`
	DisplayName string               `json:"displayName"`
	Members     []SCIMGroupMemberRef `json:"members,omitempty"`
}

type SCIMListResponse struct {
	Schemas      []string    `json:"schemas"`
	TotalResults int         `json:"totalResults"`
	StartIndex   int         `json:"startIndex"`
	ItemsPerPage int         `json:"itemsPerPage"`
	Resources    interface{} `json:"Resources"`
}

// SCIMPatchOp is RFC 7644 §3.5.2's PatchOp request body, restricted to the
// "add"/"remove" group-membership operations this service actually
// implements (D166's directory/group sync trigger).
type SCIMPatchOp struct {
	Schemas    []string `json:"schemas"`
	Operations []struct {
		Op    string      `json:"op"`
		Path  string      `json:"path"`
		Value interface{} `json:"value"`
	} `json:"Operations"`
}

type SCIMError struct {
	Schemas []string `json:"schemas"`
	Detail  string   `json:"detail"`
	Status  string   `json:"status"`
}

const SCIMErrorSchema = "urn:ietf:params:scim:api:messages:2.0:Error"
const SCIMListResponseSchema = "urn:ietf:params:scim:api:messages:2.0:ListResponse"
const SCIMUserSchema = "urn:ietf:params:scim:schemas:core:2.0:User"
const SCIMGroupSchema = "urn:ietf:params:scim:schemas:core:2.0:Group"
