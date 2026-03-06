package domain

import (
	"fmt"
	"strings"
)

// Attachment represents a file attachment for a notification.
// Attachments can be provided either as inline data or as a URL to fetch from.
type Attachment struct {
	// Filename is the name of the file (required)
	Filename string `json:"filename"`

	// ContentType is the MIME type (e.g., "application/pdf", "image/png") (required)
	ContentType string `json:"content_type"`

	// Data is the raw file content (optional if URL is provided)
	// Will be base64 encoded when serialized to JSON
	Data []byte `json:"data,omitempty"`

	// URL is an alternative to Data - a URL to fetch the attachment from (optional if Data is provided)
	URL string `json:"url,omitempty"`

	// Size is the file size in bytes
	Size int64 `json:"size"`

	// ContentID is used for inline images in HTML emails (optional)
	// Format: "cid:unique-id" for referencing in HTML as <img src="cid:unique-id">
	ContentID string `json:"content_id,omitempty"`

	// Disposition is the Content-Disposition header value (optional)
	// Common values: "attachment", "inline"
	Disposition string `json:"disposition,omitempty"`
}

// NewAttachment creates a new attachment with inline data.
func NewAttachment(filename, contentType string, data []byte) (*Attachment, error) {
	if filename == "" {
		return nil, fmt.Errorf("attachment filename is required")
	}
	if contentType == "" {
		return nil, fmt.Errorf("attachment content type is required")
	}

	return &Attachment{
		Filename:    filename,
		ContentType: contentType,
		Data:        data,
		Size:        int64(len(data)),
		Disposition: "attachment", // Default disposition
	}, nil
}

// NewAttachmentFromURL creates a new attachment that references an external URL.
func NewAttachmentFromURL(filename, contentType, url string) (*Attachment, error) {
	if filename == "" {
		return nil, fmt.Errorf("attachment filename is required")
	}
	if contentType == "" {
		return nil, fmt.Errorf("attachment content type is required")
	}
	if url == "" {
		return nil, fmt.Errorf("attachment URL is required")
	}

	// Basic URL validation
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return nil, fmt.Errorf("invalid URL format: must start with http:// or https://")
	}

	return &Attachment{
		Filename:    filename,
		ContentType: contentType,
		URL:         url,
		Size:        0, // Size unknown for URL-based attachments
		Disposition: "attachment",
	}, nil
}

// NewInlineAttachment creates an inline attachment (e.g., for embedded images in HTML emails).
func NewInlineAttachment(filename, contentType, contentID string, data []byte) (*Attachment, error) {
	if filename == "" {
		return nil, fmt.Errorf("attachment filename is required")
	}
	if contentType == "" {
		return nil, fmt.Errorf("attachment content type is required")
	}
	if contentID == "" {
		return nil, fmt.Errorf("content ID is required for inline attachments")
	}

	return &Attachment{
		Filename:    filename,
		ContentType: contentType,
		Data:        data,
		Size:        int64(len(data)),
		ContentID:   contentID,
		Disposition: "inline",
	}, nil
}

// Validate checks if the attachment is valid.
func (a *Attachment) Validate() error {
	if a.Filename == "" {
		return fmt.Errorf("attachment filename is required")
	}
	if a.ContentType == "" {
		return fmt.Errorf("attachment content type is required")
	}

	// Must have either data or URL
	if len(a.Data) == 0 && a.URL == "" {
		return fmt.Errorf("attachment must have either data or URL")
	}

	// URL validation if provided
	if a.URL != "" && !strings.HasPrefix(a.URL, "http://") && !strings.HasPrefix(a.URL, "https://") {
		return fmt.Errorf("invalid URL format: must start with http:// or https://")
	}

	return nil
}

// IsURL returns true if the attachment is URL-based.
func (a *Attachment) IsURL() bool {
	return a.URL != ""
}

// IsInline returns true if the attachment has inline data.
func (a *Attachment) IsInline() bool {
	return len(a.Data) > 0
}

// IsEmbedded returns true if the attachment is an embedded inline image (has ContentID).
func (a *Attachment) IsEmbedded() bool {
	return a.ContentID != ""
}

// SizeKB returns the attachment size in kilobytes.
func (a *Attachment) SizeKB() float64 {
	return float64(a.Size) / 1024.0
}

// SizeMB returns the attachment size in megabytes.
func (a *Attachment) SizeMB() float64 {
	return float64(a.Size) / (1024.0 * 1024.0)
}
