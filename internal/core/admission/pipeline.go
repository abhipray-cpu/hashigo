package admission

import (
	"fmt"
	"time"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

// PipelineStage represents a single stage in the admission pipeline.
// This interface allows for easy extension with custom stages.
type PipelineStage interface {
	Execute(notification *domain.Notification) error
}

// Pipeline orchestrates the admission process through multiple stages.
// The default value is: Sanitize -> Enrich -> Validate
// This design allows for easy extension by adding new stages or reordering existing ones.
type Pipeline struct {
	stages []PipelineStage
}

// NewPipeline creates a new Pipeline with default stages.
// Default order: Idempotency -> Sanitizer -> Enricher -> Validator
func NewPipeline() *Pipeline {
	return &Pipeline{
		stages: []PipelineStage{
			NewIdempotencyStage(NewInMemoryIdempotencyStore(24 * time.Hour)),
			&SanitizerStage{sanitizer: NewSanitizer()},
			&EnricherStage{enricher: NewEnricher()},
			&ValidatorStage{validator: NewValidator()},
		},
	}
}

// NewPipelineWithComponents creates a Pipeline with custom components.
// This allows users to provide their own configured instances.
// The IdempotencyStage is always included as the first stage (same as NewPipeline).
func NewPipelineWithComponents(sanitizer *Sanitizer, enricher *Enricher, validator *Validator) *Pipeline {
	return &Pipeline{
		stages: []PipelineStage{
			NewIdempotencyStage(NewInMemoryIdempotencyStore(24 * time.Hour)),
			&SanitizerStage{sanitizer: sanitizer},
			&EnricherStage{enricher: enricher},
			&ValidatorStage{validator: validator},
		},
	}
}

// NewPipelineWithStages creates a Pipeline with custom stages.
// This provides maximum flexibility for users to define their own admission flow.
func NewPipelineWithStages(stages ...PipelineStage) *Pipeline {
	return &Pipeline{
		stages: stages,
	}
}

// Process runs the notification through all pipeline stages.
// Stages are executed in order, and processing stops on first error.
func (p *Pipeline) Process(notification *domain.Notification) error {
	if notification == nil {
		return fmt.Errorf("notification cannot be nil")
	}

	for _, stage := range p.stages {
		if err := stage.Execute(notification); err != nil {
			return err
		}
	}

	return nil
}

// ProcessBatch processes a batch of notifications through the pipeline.
// Each notification is processed independently, and errors are collected.
// This allows partial success - some notifications may succeed while others fail.
func (p *Pipeline) ProcessBatch(notifications []*domain.Notification) []error {
	errors := make([]error, len(notifications))

	for i, notification := range notifications {
		errors[i] = p.Process(notification)
	}

	return errors
}

// AddStage adds a new stage to the end of the pipeline.
// This allows runtime extension of the pipeline.
func (p *Pipeline) AddStage(stage PipelineStage) {
	p.stages = append(p.stages, stage)
}

// InsertStage inserts a stage at a specific position in the pipeline.
// This allows precise control over stage ordering.
func (p *Pipeline) InsertStage(index int, stage PipelineStage) {
	if index < 0 || index > len(p.stages) {
		index = len(p.stages)
	}

	p.stages = append(p.stages[:index], append([]PipelineStage{stage}, p.stages[index:]...)...)
}

// RemoveStage removes a stage at a specific position.
// This allows runtime modification of the pipeline.
func (p *Pipeline) RemoveStage(index int) {
	if index >= 0 && index < len(p.stages) {
		p.stages = append(p.stages[:index], p.stages[index+1:]...)
	}
}

// GetStages returns a copy of the current stages.
// This allows inspection of the pipeline configuration.
func (p *Pipeline) GetStages() []PipelineStage {
	stages := make([]PipelineStage, len(p.stages))
	copy(stages, p.stages)
	return stages
}

// SanitizerStage wraps the Sanitizer as a PipelineStage.
type SanitizerStage struct {
	sanitizer *Sanitizer
}

// Execute runs the sanitizer on the notification.
func (s *SanitizerStage) Execute(notification *domain.Notification) error {
	return s.sanitizer.Sanitize(notification)
}

// EnricherStage wraps the Enricher as a PipelineStage.
type EnricherStage struct {
	enricher *Enricher
}

// Execute runs the enricher on the notification.
func (e *EnricherStage) Execute(notification *domain.Notification) error {
	return e.enricher.Enrich(notification)
}

// ValidatorStage wraps the Validator as a PipelineStage.
type ValidatorStage struct {
	validator *Validator
}

// Execute runs the validator on the notification.
func (v *ValidatorStage) Execute(notification *domain.Notification) error {
	return v.validator.Validate(notification)
}
