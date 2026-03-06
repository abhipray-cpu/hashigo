package domain_test

import (
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestNewAttachment(t *testing.T) {
	tests := []struct {
		name        string
		filename    string
		contentType string
		data        []byte
		wantErr     bool
		errMsg      string
	}{
		{
			name:        "Valid attachment with data",
			filename:    "document.pdf",
			contentType: "application/pdf",
			data:        []byte("fake pdf content"),
			wantErr:     false,
		},
		{
			name:        "Valid attachment with empty data",
			filename:    "image.png",
			contentType: "image/png",
			data:        []byte{},
			wantErr:     false,
		},
		{
			name:        "Invalid - empty filename",
			filename:    "",
			contentType: "application/pdf",
			data:        []byte("content"),
			wantErr:     true,
			errMsg:      "filename is required",
		},
		{
			name:        "Invalid - empty content type",
			filename:    "document.pdf",
			contentType: "",
			data:        []byte("content"),
			wantErr:     true,
			errMsg:      "content type is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, err := domain.NewAttachment(tt.filename, tt.contentType, tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewAttachment() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if err != nil && tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("NewAttachment() error = %v, want to contain %v", err.Error(), tt.errMsg)
				}
				return
			}
			if a.Filename != tt.filename {
				t.Errorf("Attachment.Filename = %v, want %v", a.Filename, tt.filename)
			}
			if a.ContentType != tt.contentType {
				t.Errorf("Attachment.ContentType = %v, want %v", a.ContentType, tt.contentType)
			}
			if a.Size != int64(len(tt.data)) {
				t.Errorf("Attachment.Size = %v, want %v", a.Size, len(tt.data))
			}
		})
	}
}

func TestNewAttachmentFromURL(t *testing.T) {
	tests := []struct {
		name        string
		filename    string
		contentType string
		url         string
		wantErr     bool
		errMsg      string
	}{
		{
			name:        "Valid attachment with URL",
			filename:    "document.pdf",
			contentType: "application/pdf",
			url:         "https://example.com/files/document.pdf",
			wantErr:     false,
		},
		{
			name:        "Invalid - empty filename",
			filename:    "",
			contentType: "application/pdf",
			url:         "https://example.com/file.pdf",
			wantErr:     true,
			errMsg:      "filename is required",
		},
		{
			name:        "Invalid - empty content type",
			filename:    "document.pdf",
			contentType: "",
			url:         "https://example.com/file.pdf",
			wantErr:     true,
			errMsg:      "content type is required",
		},
		{
			name:        "Invalid - empty URL",
			filename:    "document.pdf",
			contentType: "application/pdf",
			url:         "",
			wantErr:     true,
			errMsg:      "URL is required",
		},
		{
			name:        "Invalid - malformed URL",
			filename:    "document.pdf",
			contentType: "application/pdf",
			url:         "not-a-url",
			wantErr:     true,
			errMsg:      "invalid URL",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a, err := domain.NewAttachmentFromURL(tt.filename, tt.contentType, tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewAttachmentFromURL() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				if err != nil && tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("NewAttachmentFromURL() error = %v, want to contain %v", err.Error(), tt.errMsg)
				}
				return
			}
			if a.URL != tt.url {
				t.Errorf("Attachment.URL = %v, want %v", a.URL, tt.url)
			}
			if a.Size != 0 {
				t.Errorf("Attachment.Size = %v, want 0 for URL-based attachment", a.Size)
			}
		})
	}
}

func TestAttachment_Validate(t *testing.T) {
	tests := []struct {
		name       string
		attachment domain.Attachment
		wantErr    bool
	}{
		{
			name: "Valid with data",
			attachment: domain.Attachment{
				Filename:    "test.pdf",
				ContentType: "application/pdf",
				Data:        []byte("content"),
				Size:        7,
			},
			wantErr: false,
		},
		{
			name: "Valid with URL",
			attachment: domain.Attachment{
				Filename:    "test.pdf",
				ContentType: "application/pdf",
				URL:         "https://example.com/test.pdf",
			},
			wantErr: false,
		},
		{
			name: "Invalid - empty filename",
			attachment: domain.Attachment{
				ContentType: "application/pdf",
				Data:        []byte("content"),
			},
			wantErr: true,
		},
		{
			name: "Invalid - empty content type",
			attachment: domain.Attachment{
				Filename: "test.pdf",
				Data:     []byte("content"),
			},
			wantErr: true,
		},
		{
			name: "Invalid - no data or URL",
			attachment: domain.Attachment{
				Filename:    "test.pdf",
				ContentType: "application/pdf",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.attachment.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Attachment.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAttachment_IsURL(t *testing.T) {
	tests := []struct {
		name       string
		attachment domain.Attachment
		want       bool
	}{
		{
			name: "Has URL",
			attachment: domain.Attachment{
				URL: "https://example.com/file.pdf",
			},
			want: true,
		},
		{
			name: "No URL",
			attachment: domain.Attachment{
				Data: []byte("content"),
			},
			want: false,
		},
		{
			name:       "Empty attachment",
			attachment: domain.Attachment{},
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.attachment.IsURL(); got != tt.want {
				t.Errorf("Attachment.IsURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAttachment_IsInline(t *testing.T) {
	tests := []struct {
		name       string
		attachment domain.Attachment
		want       bool
	}{
		{
			name: "Has inline data",
			attachment: domain.Attachment{
				Data: []byte("content"),
			},
			want: true,
		},
		{
			name: "No inline data",
			attachment: domain.Attachment{
				URL: "https://example.com/file.pdf",
			},
			want: false,
		},
		{
			name:       "Empty attachment",
			attachment: domain.Attachment{},
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.attachment.IsInline(); got != tt.want {
				t.Errorf("Attachment.IsInline() = %v, want %v", got, tt.want)
			}
		})
	}
}
