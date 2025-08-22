package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// PutSinkPolicyInput represents the PutSinkPolicyInput schema from the OpenAPI specification
type PutSinkPolicyInput struct {
	Policy interface{} `json:"Policy"`
	Sinkidentifier interface{} `json:"SinkIdentifier"`
}

// CreateSinkOutput represents the CreateSinkOutput schema from the OpenAPI specification
type CreateSinkOutput struct {
	Id interface{} `json:"Id,omitempty"`
	Name interface{} `json:"Name,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Arn interface{} `json:"Arn,omitempty"`
}

// ListSinksOutput represents the ListSinksOutput schema from the OpenAPI specification
type ListSinksOutput struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Items interface{} `json:"Items"`
}

// DeleteSinkInput represents the DeleteSinkInput schema from the OpenAPI specification
type DeleteSinkInput struct {
	Identifier interface{} `json:"Identifier"`
}

// ListAttachedLinksOutput represents the ListAttachedLinksOutput schema from the OpenAPI specification
type ListAttachedLinksOutput struct {
	Items interface{} `json:"Items"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// ListSinksItem represents the ListSinksItem schema from the OpenAPI specification
type ListSinksItem struct {
	Arn interface{} `json:"Arn,omitempty"`
	Id interface{} `json:"Id,omitempty"`
	Name interface{} `json:"Name,omitempty"`
}

// PutSinkPolicyOutput represents the PutSinkPolicyOutput schema from the OpenAPI specification
type PutSinkPolicyOutput struct {
	Policy interface{} `json:"Policy,omitempty"`
	Sinkarn interface{} `json:"SinkArn,omitempty"`
	Sinkid interface{} `json:"SinkId,omitempty"`
}

// CreateLinkOutput represents the CreateLinkOutput schema from the OpenAPI specification
type CreateLinkOutput struct {
	Resourcetypes interface{} `json:"ResourceTypes,omitempty"`
	Sinkarn interface{} `json:"SinkArn,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Arn interface{} `json:"Arn,omitempty"`
	Id interface{} `json:"Id,omitempty"`
	Label interface{} `json:"Label,omitempty"`
	Labeltemplate interface{} `json:"LabelTemplate,omitempty"`
}

// UpdateLinkOutput represents the UpdateLinkOutput schema from the OpenAPI specification
type UpdateLinkOutput struct {
	Labeltemplate interface{} `json:"LabelTemplate,omitempty"`
	Resourcetypes interface{} `json:"ResourceTypes,omitempty"`
	Sinkarn interface{} `json:"SinkArn,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Arn interface{} `json:"Arn,omitempty"`
	Id interface{} `json:"Id,omitempty"`
	Label interface{} `json:"Label,omitempty"`
}

// GetSinkPolicyOutput represents the GetSinkPolicyOutput schema from the OpenAPI specification
type GetSinkPolicyOutput struct {
	Sinkid interface{} `json:"SinkId,omitempty"`
	Policy interface{} `json:"Policy,omitempty"`
	Sinkarn interface{} `json:"SinkArn,omitempty"`
}

// GetSinkOutput represents the GetSinkOutput schema from the OpenAPI specification
type GetSinkOutput struct {
	Arn interface{} `json:"Arn,omitempty"`
	Id interface{} `json:"Id,omitempty"`
	Name interface{} `json:"Name,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
}

// DeleteSinkOutput represents the DeleteSinkOutput schema from the OpenAPI specification
type DeleteSinkOutput struct {
}

// TagResourceOutput represents the TagResourceOutput schema from the OpenAPI specification
type TagResourceOutput struct {
}

// ListLinksOutput represents the ListLinksOutput schema from the OpenAPI specification
type ListLinksOutput struct {
	Items interface{} `json:"Items"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// GetSinkInput represents the GetSinkInput schema from the OpenAPI specification
type GetSinkInput struct {
	Identifier interface{} `json:"Identifier"`
}

// ListLinksInput represents the ListLinksInput schema from the OpenAPI specification
type ListLinksInput struct {
	Maxresults interface{} `json:"MaxResults,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// GetLinkOutput represents the GetLinkOutput schema from the OpenAPI specification
type GetLinkOutput struct {
	Label interface{} `json:"Label,omitempty"`
	Labeltemplate interface{} `json:"LabelTemplate,omitempty"`
	Resourcetypes interface{} `json:"ResourceTypes,omitempty"`
	Sinkarn interface{} `json:"SinkArn,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Arn interface{} `json:"Arn,omitempty"`
	Id interface{} `json:"Id,omitempty"`
}

// CreateSinkInput represents the CreateSinkInput schema from the OpenAPI specification
type CreateSinkInput struct {
	Name interface{} `json:"Name"`
	Tags interface{} `json:"Tags,omitempty"`
}

// CreateLinkInput represents the CreateLinkInput schema from the OpenAPI specification
type CreateLinkInput struct {
	Tags interface{} `json:"Tags,omitempty"`
	Labeltemplate interface{} `json:"LabelTemplate"`
	Resourcetypes interface{} `json:"ResourceTypes"`
	Sinkidentifier interface{} `json:"SinkIdentifier"`
}

// ListAttachedLinksItem represents the ListAttachedLinksItem schema from the OpenAPI specification
type ListAttachedLinksItem struct {
	Label interface{} `json:"Label,omitempty"`
	Linkarn interface{} `json:"LinkArn,omitempty"`
	Resourcetypes interface{} `json:"ResourceTypes,omitempty"`
}

// TagMapOutput represents the TagMapOutput schema from the OpenAPI specification
type TagMapOutput struct {
}

// ListLinksItem represents the ListLinksItem schema from the OpenAPI specification
type ListLinksItem struct {
	Id interface{} `json:"Id,omitempty"`
	Label interface{} `json:"Label,omitempty"`
	Resourcetypes interface{} `json:"ResourceTypes,omitempty"`
	Sinkarn interface{} `json:"SinkArn,omitempty"`
	Arn interface{} `json:"Arn,omitempty"`
}

// ListSinksInput represents the ListSinksInput schema from the OpenAPI specification
type ListSinksInput struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Maxresults interface{} `json:"MaxResults,omitempty"`
}

// UntagResourceOutput represents the UntagResourceOutput schema from the OpenAPI specification
type UntagResourceOutput struct {
}

// ListAttachedLinksInput represents the ListAttachedLinksInput schema from the OpenAPI specification
type ListAttachedLinksInput struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Sinkidentifier interface{} `json:"SinkIdentifier"`
	Maxresults interface{} `json:"MaxResults,omitempty"`
}

// UntagResourceInput represents the UntagResourceInput schema from the OpenAPI specification
type UntagResourceInput struct {
}

// TagResourceInput represents the TagResourceInput schema from the OpenAPI specification
type TagResourceInput struct {
	Tags interface{} `json:"Tags"`
}

// ListTagsForResourceOutput represents the ListTagsForResourceOutput schema from the OpenAPI specification
type ListTagsForResourceOutput struct {
	Tags interface{} `json:"Tags,omitempty"`
}

// GetSinkPolicyInput represents the GetSinkPolicyInput schema from the OpenAPI specification
type GetSinkPolicyInput struct {
	Sinkidentifier interface{} `json:"SinkIdentifier"`
}

// DeleteLinkOutput represents the DeleteLinkOutput schema from the OpenAPI specification
type DeleteLinkOutput struct {
}

// UpdateLinkInput represents the UpdateLinkInput schema from the OpenAPI specification
type UpdateLinkInput struct {
	Identifier interface{} `json:"Identifier"`
	Resourcetypes interface{} `json:"ResourceTypes"`
}

// DeleteLinkInput represents the DeleteLinkInput schema from the OpenAPI specification
type DeleteLinkInput struct {
	Identifier interface{} `json:"Identifier"`
}

// GetLinkInput represents the GetLinkInput schema from the OpenAPI specification
type GetLinkInput struct {
	Identifier interface{} `json:"Identifier"`
}

// ListTagsForResourceInput represents the ListTagsForResourceInput schema from the OpenAPI specification
type ListTagsForResourceInput struct {
}

// TagMapInput represents the TagMapInput schema from the OpenAPI specification
type TagMapInput struct {
}
