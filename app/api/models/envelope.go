// Package models has the JSON types of the API, as its description has them. It is plain data without HTTP, so that any
// package can import it. Generated types will go in types.gen.go.
package models

// ClusterInfo says which nodes took part in a request. On a single node both are the same.
type ClusterInfo struct {
	ProcessedBy string `json:"p"` // The node that handled the request.
	Self        string `json:"s"` // The node that the client is connected to.
}

// Envelope is what every answer has.
type Envelope[T any] struct {
	Cluster ClusterInfo `json:"c"`
	Data    T           `json:"data"`
}

// WriteEnvelope is the answer to a write that succeeded.
type WriteEnvelope[T any] struct {
	Cluster   ClusterInfo `json:"c"`
	Data      T           `json:"data"`
	Changeset string      `json:"changeset"` // The ID of what the write produced.
	Warnings  []Warning   `json:"warnings"`
}

// Warning is about something that was accepted, but is probably not what was meant.
//
// PROPOSED: RFC 0008 does not say what a warning looks like.
type Warning struct {
	Message string `json:"message"`
}

// ListEnvelope is one page of a list.
type ListEnvelope[T any] struct {
	Cluster ClusterInfo `json:"c"`
	Data    []T         `json:"data"`
	Page    Page        `json:"page"`
}

// Page says how to go on with a list.
type Page struct {
	Next string `json:"next"` // The cursor of the next page. Empty on the last one.
}

// FanOutEnvelope is an answer that was put together from several nodes.
type FanOutEnvelope[T any] struct {
	Cluster ClusterInfo `json:"c"`
	Data    T           `json:"data"`
	Missing []string    `json:"missing"` // The nodes that did not answer. If there are any, Data is not complete.
}
