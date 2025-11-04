# Requirements Document

## Introduction

The application is experiencing a template error where the "sub" function is not defined. The admin orders index template uses `sub` and `add` functions for pagination navigation, but these custom template functions are not registered with the Gin template engine. This feature will implement custom template functions to support mathematical operations in Go templates, specifically for pagination and other template calculations.

## Requirements

### Requirement 1

**User Story:** As a developer, I want custom template functions available in all templates, so that I can perform mathematical operations like addition and subtraction in template expressions.

#### Acceptance Criteria

1. WHEN the template engine is initialized THEN the system SHALL register custom template functions including `add`, `sub`, `mul`, and `div`
2. WHEN a template uses the `sub` function THEN the system SHALL subtract the second parameter from the first parameter and return the result
3. WHEN a template uses the `add` function THEN the system SHALL add the two parameters together and return the result
4. WHEN a template uses the `mul` function THEN the system SHALL multiply the two parameters together and return the result
5. WHEN a template uses the `div` function THEN the system SHALL divide the first parameter by the second parameter and return the result

### Requirement 2

**User Story:** As an admin user, I want the pagination controls to work correctly on the orders index page, so that I can navigate through multiple pages of orders without encountering template errors.

#### Acceptance Criteria

1. WHEN viewing the admin orders index page with multiple pages THEN the system SHALL display pagination controls without template errors
2. WHEN clicking the "Trước" (Previous) button THEN the system SHALL navigate to the previous page using the `sub` function correctly
3. WHEN clicking the "Sau" (Next) button THEN the system SHALL navigate to the next page using the `add` function correctly
4. WHEN the current page is 1 THEN the system SHALL not display the "Trước" (Previous) button
5. WHEN the current page is the last page THEN the system SHALL not display the "Sau" (Next) button

### Requirement 3

**User Story:** As a developer, I want template functions to handle edge cases gracefully, so that the application remains stable even with invalid inputs.

#### Acceptance Criteria

1. WHEN template functions receive non-numeric inputs THEN the system SHALL handle the error gracefully without crashing
2. WHEN the `div` function receives zero as the second parameter THEN the system SHALL handle division by zero appropriately
3. WHEN template functions receive nil or empty values THEN the system SHALL return appropriate default values
4. WHEN template functions encounter errors THEN the system SHALL log the error and continue template rendering

### Requirement 4

**User Story:** As a developer, I want additional utility template functions available, so that I can perform common template operations without complex logic in controllers.

#### Acceptance Criteria

1. WHEN templates need to generate sequences THEN the system SHALL provide a `sequence` function that generates a range of numbers
2. WHEN templates need to format numbers THEN the system SHALL provide number formatting functions
3. WHEN templates need to check conditions THEN the system SHALL provide comparison functions like `eq`, `ne`, `gt`, `lt`
4. WHEN templates need string operations THEN the system SHALL provide basic string manipulation functions