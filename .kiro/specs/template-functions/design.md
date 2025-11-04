# Design Document

## Overview

This design implements custom template functions for the Gin web framework to support mathematical operations and utility functions in HTML templates. The solution will create a centralized template function registry that can be easily extended and will integrate seamlessly with the existing Gin template loading mechanism.

## Architecture

The template functions will be implemented using Go's `html/template.FuncMap` feature, which allows registering custom functions that can be called from within templates. The architecture consists of:

1. **Template Function Registry**: A centralized location where all custom template functions are defined
2. **Template Engine Integration**: Modification to the main.go file to register functions before loading templates
3. **Function Implementations**: Individual function implementations for mathematical and utility operations
4. **Error Handling**: Graceful error handling for edge cases and invalid inputs

## Components and Interfaces

### Template Function Registry (`utils/template_functions.go`)

```go
package utils

import (
    "html/template"
    "strconv"
)

// GetTemplateFunctions returns a FuncMap with all custom template functions
func GetTemplateFunctions() template.FuncMap {
    return template.FuncMap{
        "add":      add,
        "sub":      sub,
        "mul":      mul,
        "div":      div,
        "sequence": sequence,
        "eq":       eq,
        "ne":       ne,
        "gt":       gt,
        "lt":       lt,
    }
}
```

### Mathematical Functions

- `add(a, b interface{}) int`: Adds two numbers
- `sub(a, b interface{}) int`: Subtracts b from a
- `mul(a, b interface{}) int`: Multiplies two numbers
- `div(a, b interface{}) int`: Divides a by b (with zero-division protection)

### Utility Functions

- `sequence(start, end int) []int`: Generates a sequence of numbers from start to end
- `eq(a, b interface{}) bool`: Checks if two values are equal
- `ne(a, b interface{}) bool`: Checks if two values are not equal
- `gt(a, b interface{}) bool`: Checks if a is greater than b
- `lt(a, b interface{}) bool`: Checks if a is less than b

### Template Engine Integration

The main.go file will be modified to register the custom functions before loading HTML templates:

```go
// Create a new template with custom functions
tmpl := template.New("").Funcs(utils.GetTemplateFunctions())

// Parse templates with the custom functions
tmpl, err := tmpl.ParseGlob("templates/**/*.html")
if err != nil {
    log.Fatal("Failed to parse templates:", err)
}

// Set the parsed templates to Gin
r.SetHTMLTemplate(tmpl)
```

## Data Models

No new data models are required for this feature. The template functions will work with existing data types passed from controllers to templates.

## Error Handling

### Type Conversion Errors
- Functions will attempt to convert interface{} parameters to appropriate numeric types
- Invalid conversions will return zero values and log warnings
- Templates will continue rendering with default values

### Division by Zero
- The `div` function will check for zero divisors
- Returns zero and logs a warning when division by zero is attempted

### Nil/Empty Values
- Functions will handle nil inputs gracefully
- Empty or nil values will be treated as zero for mathematical operations

### Template Parsing Errors
- Template parsing errors will be caught during application startup
- Detailed error messages will be logged to help with debugging

## Testing Strategy

### Unit Tests
- Test each template function individually with various input types
- Test edge cases like nil values, zero division, and type conversion errors
- Verify error handling and logging behavior

### Integration Tests
- Test template rendering with the custom functions
- Verify pagination functionality works correctly in admin pages
- Test template function behavior in actual HTML templates

### Manual Testing
- Verify the admin orders page pagination works without errors
- Test various mathematical operations in templates
- Confirm error handling doesn't crash the application

### Test Cases for Mathematical Functions
```go
func TestAdd(t *testing.T) {
    tests := []struct {
        a, b     interface{}
        expected int
    }{
        {1, 2, 3},
        {"1", "2", 3},
        {1.5, 2.5, 4},
        {nil, 5, 5},
        {"invalid", 5, 5},
    }
    // Test implementation
}
```

### Test Cases for Pagination
- Test pagination with 1 page (no pagination controls)
- Test pagination with multiple pages
- Test first page (no previous button)
- Test last page (no next button)
- Test middle pages (both buttons visible)

## Implementation Notes

1. **Backward Compatibility**: The implementation maintains full backward compatibility with existing templates
2. **Performance**: Template functions are lightweight and won't impact rendering performance
3. **Extensibility**: New functions can be easily added to the registry
4. **Type Safety**: Functions handle type conversion safely with appropriate fallbacks
5. **Logging**: Errors are logged for debugging but don't interrupt template rendering