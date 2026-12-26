package notifuse_mjml

import (
	"context"
	"fmt"
	"time"

	"github.com/Notifuse/liquidgo/liquid"
	"github.com/Notifuse/liquidgo/liquid/tags"
)

// Security limits for Liquid template rendering
const (
	DefaultRenderTimeout   = 5 * time.Second
	DefaultMaxTemplateSize = 100 * 1024       // 100KB
	DefaultMaxMemory       = 10 * 1024 * 1024 // 10MB (informational, not enforced by Go Liquid)
)

// SecureLiquidEngine wraps the liquidgo engine with security protections
type SecureLiquidEngine struct {
	timeout time.Duration
	maxSize int
	env     *liquid.Environment
}

// NewSecureLiquidEngine creates a new secure liquidgo engine with default settings
func NewSecureLiquidEngine() *SecureLiquidEngine {
	env := liquid.NewEnvironment()
	tags.RegisterStandardTags(env)
	_ = env.RegisterFilter(&emailFilters{})

	return &SecureLiquidEngine{
		timeout: DefaultRenderTimeout,
		maxSize: DefaultMaxTemplateSize,
		env:     env,
	}
}

// NewSecureLiquidEngineWithOptions creates a new secure liquidgo engine with custom settings
func NewSecureLiquidEngineWithOptions(timeout time.Duration, maxSize int) *SecureLiquidEngine {
	env := liquid.NewEnvironment()
	tags.RegisterStandardTags(env)
	_ = env.RegisterFilter(&emailFilters{})

	return &SecureLiquidEngine{
		timeout: timeout,
		maxSize: maxSize,
		env:     env,
	}
}

// RenderWithTimeout renders a Liquid template with timeout and size protection.
// The output is plain text: for the HTML of an email use RenderHTMLWithTimeout.
func (s *SecureLiquidEngine) RenderWithTimeout(content string, data map[string]interface{}) (string, error) {
	return s.render(content, data, plainLiquidOutput)
}

// RenderHTMLWithTimeout is RenderWithTimeout with every Liquid output HTML-escaped.
func (s *SecureLiquidEngine) RenderHTMLWithTimeout(content string, data map[string]interface{}) (string, error) {
	return s.render(content, data, escapeLiquidOutput)
}

func (s *SecureLiquidEngine) render(content string, data map[string]interface{}, outputFilter func(interface{}) interface{}) (string, error) {
	// Validate template size
	if len(content) > s.maxSize {
		return "", fmt.Errorf("template size (%d bytes) exceeds maximum allowed size (%d bytes)", len(content), s.maxSize)
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	// Channel to receive result or error
	resultChan := make(chan string, 1)
	errorChan := make(chan error, 1)

	// Run rendering in goroutine with panic recovery
	go func() {
		defer func() {
			if r := recover(); r != nil {
				errorChan <- fmt.Errorf("panic during liquid rendering: %v", r)
			}
		}()

		// Parse the template
		tmpl, err := liquid.ParseTemplate(content, &liquid.TemplateOptions{
			Environment: s.env,
		})
		if err != nil {
			errorChan <- fmt.Errorf("liquid parsing failed: %w", err)
			return
		}

		rendered := tmpl.Render(data, &liquid.RenderOptions{GlobalFilter: outputFilter})
		resultChan <- rendered
	}()

	// Wait for result, error, or timeout
	select {
	case result := <-resultChan:
		return result, nil
	case err := <-errorChan:
		return "", err
	case <-ctx.Done():
		return "", fmt.Errorf("liquid rendering timeout after %v (possible infinite loop or excessive computation)", s.timeout)
	}
}

// Render is a convenience method that calls RenderWithTimeout
func (s *SecureLiquidEngine) Render(content string, data map[string]interface{}) (string, error) {
	return s.RenderWithTimeout(content, data)
}
