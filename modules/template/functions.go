package template

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"text/template"
	"unicode"

	"github.com/kousha/gometa/errors"
)

// DefaultFunctions returns the default template functions for code generation
func DefaultFunctions() template.FuncMap {
	return template.FuncMap{
		// String case conversions
		"camelCase":  ToCamelCase,
		"pascalCase": ToPascalCase,
		"snakeCase":  ToSnakeCase,
		"kebabCase":  ToKebabCase,
		"title":      ToTitle,
		"lower":      strings.ToLower,
		"upper":      strings.ToUpper,

		// Pluralization
		"pluralize":   Pluralize,
		"singularize": Singularize,

		// String operations
		"join":      strings.Join,
		"split":     strings.Split,
		"trim":      strings.TrimSpace,
		"trimLeft":  strings.TrimLeft,
		"trimRight": strings.TrimRight,
		"replace":   strings.ReplaceAll,
		"contains":  strings.Contains,
		"hasPrefix": strings.HasPrefix,
		"hasSuffix": strings.HasSuffix,
		"repeat":    strings.Repeat,

		// Type conversions
		"toString": ToString,
		"toInt":    ToInt,

		// Code generation helpers
		"goType":            GoType,
		"qualifiedGoType":   QualifiedGoType,
		"sqlType":           SQLType,
		"sqlTypeForDialect": SQLTypeForDialect,
		"sqlFieldType":      SQLFieldType,
		"sqlPlaceholder":    SQLPlaceholder,
		"sqlPrimaryKey":     SQLPrimaryKey,
		"sqlTimestampType":  SQLTimestampType,
		"jsonTag":           JSONTag,
		"dbTag":             DBTag,
		"validationTag":     ValidationTag,
		"structTag":         StructTag,
		"goDefaultValue":    GoDefaultValue,

		// Formatting
		"indent":      Indent,
		"dedent":      Dedent,
		"comment":     Comment,
		"lineComment": LineComment,

		// Logic helpers
		"default": Default,
		"add":     Add,
		"sub":     Sub,
		"mul":     Mul,
		"div":     Div,
		"mod":     Mod,

		// Map/dict helpers
		"dict": Dict,
		"set":  Set,

		// Field filtering
		"isStandardField":         IsStandardField,
		"isRelationshipField":     IsRelationshipField,
		"nonStandardFieldIndex":   NonStandardFieldIndex,
		"countNonStandardFields":  CountNonStandardFields,
		"sqlInsertPlaceholders":   SQLInsertPlaceholders,
		"nonStandardFieldsBefore": NonStandardFieldsBefore,

		// Additional functions for fixes
		"isPascalCase":      IsPascalCase,
		"qualifyDomainType": QualifyDomainType,
		"hasGormTag":        HasGormTag,
		"getGormType":       GetGormType,
		"seq":               Seq,
		"trimPrefix":        strings.TrimPrefix,
	}
}

// ToCamelCase converts a string to camelCase
func ToCamelCase(s string) string {
	if s == "" {
		return ""
	}

	// Handle PascalCase -> camelCase
	if unicode.IsUpper(rune(s[0])) && !strings.Contains(s, "_") && !strings.Contains(s, "-") {
		// Convert first character to lowercase
		runes := []rune(s)
		runes[0] = unicode.ToLower(runes[0])
		return string(runes)
	}

	// Split by non-alphanumeric characters
	words := splitWords(s)
	if len(words) == 0 {
		return ""
	}

	// First word lowercase, rest title case
	result := strings.ToLower(words[0])
	for i := 1; i < len(words); i++ {
		result += strings.Title(strings.ToLower(words[i]))
	}

	return result
}

// ToPascalCase converts a string to PascalCase
func ToPascalCase(s string) string {
	if s == "" {
		return ""
	}

	// If already in PascalCase (no underscores, no hyphens, starts with uppercase), return as-is
	if len(s) > 0 && unicode.IsUpper(rune(s[0])) && !strings.Contains(s, "_") && !strings.Contains(s, "-") {
		// Check if it's already properly formatted (has mixed case)
		hasLower := false
		for _, r := range s {
			if unicode.IsLower(r) {
				hasLower = true
				break
			}
		}
		if hasLower {
			return s // Already in PascalCase
		}
	}

	words := splitWords(s)
	if len(words) == 0 {
		return ""
	}

	result := ""
	for _, word := range words {
		result += strings.Title(strings.ToLower(word))
	}

	return result
}

// ToSnakeCase converts a string to snake_case
func ToSnakeCase(s string) string {
	if s == "" {
		return ""
	}

	// Handle camelCase and PascalCase
	var result strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) && i > 0 {
			// Add underscore before uppercase letter
			if i > 0 && !unicode.IsUpper(rune(s[i-1])) {
				result.WriteRune('_')
			}
		}
		result.WriteRune(unicode.ToLower(r))
	}

	// Replace non-alphanumeric with underscore
	re := regexp.MustCompile(`[^a-z0-9]+`)
	return re.ReplaceAllString(result.String(), "_")
}

// ToKebabCase converts a string to kebab-case
func ToKebabCase(s string) string {
	snake := ToSnakeCase(s)
	return strings.ReplaceAll(snake, "_", "-")
}

// ToTitle converts a string to Title Case
func ToTitle(s string) string {
	return strings.Title(strings.ToLower(s))
}

// Pluralize converts a word to its plural form (simple English rules)
func Pluralize(word string) string {
	if word == "" {
		return ""
	}

	// Simple pluralization rules
	lower := strings.ToLower(word)

	// Irregular plurals
	irregulars := map[string]string{
		"person": "people",
		"child":  "children",
		"man":    "men",
		"woman":  "women",
		"tooth":  "teeth",
		"foot":   "feet",
		"mouse":  "mice",
		"goose":  "geese",
	}

	if plural, ok := irregulars[lower]; ok {
		return matchCase(word, plural)
	}

	// Words ending in s, x, z, ch, sh
	if strings.HasSuffix(lower, "s") || strings.HasSuffix(lower, "x") ||
		strings.HasSuffix(lower, "z") || strings.HasSuffix(lower, "ch") ||
		strings.HasSuffix(lower, "sh") {
		return word + "es"
	}

	// Words ending in y preceded by consonant
	if strings.HasSuffix(lower, "y") && len(lower) > 1 {
		prevChar := lower[len(lower)-2]
		if !isVowel(rune(prevChar)) {
			return word[:len(word)-1] + "ies"
		}
	}

	// Words ending in f or fe
	if strings.HasSuffix(lower, "f") {
		return word[:len(word)-1] + "ves"
	}
	if strings.HasSuffix(lower, "fe") {
		return word[:len(word)-2] + "ves"
	}

	// Default: add s
	return word + "s"
}

// Singularize converts a plural word to its singular form
func Singularize(word string) string {
	if word == "" {
		return ""
	}

	lower := strings.ToLower(word)

	// Irregular plurals (reversed)
	irregulars := map[string]string{
		"people":   "person",
		"children": "child",
		"men":      "man",
		"women":    "woman",
		"teeth":    "tooth",
		"feet":     "foot",
		"mice":     "mouse",
		"geese":    "goose",
	}

	if singular, ok := irregulars[lower]; ok {
		return matchCase(word, singular)
	}

	// Words ending in ies
	if strings.HasSuffix(lower, "ies") && len(lower) > 3 {
		return word[:len(word)-3] + "y"
	}

	// Words ending in ves
	if strings.HasSuffix(lower, "ves") && len(lower) > 3 {
		return word[:len(word)-3] + "f"
	}

	// Words ending in es
	if strings.HasSuffix(lower, "es") && len(lower) > 2 {
		return word[:len(word)-2]
	}

	// Words ending in s
	if strings.HasSuffix(lower, "s") && len(lower) > 1 {
		return word[:len(word)-1]
	}

	return word
}

// GoType returns the Go type for a given type string
func GoType(typeStr string) string {
	typeMap := map[string]string{
		"string":    "string",
		"int":       "int",
		"int64":     "int64",
		"float":     "float64",
		"float64":   "float64",
		"bool":      "bool",
		"time":      "time.Time",
		"date":      "time.Time",
		"datetime":  "time.Time",
		"timestamp": "time.Time",
		"uuid":      "string",
		"json":      "map[string]interface{}",
	}

	if goType, ok := typeMap[strings.ToLower(typeStr)]; ok {
		return goType
	}

	return typeStr
}

// QualifiedGoType returns a qualified Go type (with package prefix for domain types)
// This is used in generated DTOs to properly reference types from other domain packages
func QualifiedGoType(typeStr string, currentPackage string) string {
	// Handle pointers
	isPointer := strings.HasPrefix(typeStr, "*")
	if isPointer {
		typeStr = strings.TrimPrefix(typeStr, "*")
	}

	// Handle slices
	isSlice := strings.HasPrefix(typeStr, "[]")
	if isSlice {
		typeStr = strings.TrimPrefix(typeStr, "[]")
	}

	// Check if it's a primitive type
	primitives := map[string]bool{
		"string":  true,
		"int":     true,
		"int8":    true,
		"int16":   true,
		"int32":   true,
		"int64":   true,
		"uint":    true,
		"uint8":   true,
		"uint16":  true,
		"uint32":  true,
		"uint64":  true,
		"float32": true,
		"float64": true,
		"bool":    true,
		"byte":    true,
		"rune":    true,
	}

	// Get base type name for qualification check
	baseType := typeStr
	if strings.Contains(typeStr, ".") {
		// Already qualified (e.g., "time.Time")
		baseType = typeStr
	} else if IsPascalCase(typeStr) && !primitives[typeStr] {
		// This is a domain type that needs qualification
		// Convert to snake_case for package name
		packageName := ToSnakeCase(typeStr)
		baseType = packageName + "." + typeStr
	}

	// Reconstruct with pointer/slice prefix
	result := baseType
	if isSlice {
		result = "[]" + result
	}
	if isPointer {
		result = "*" + result
	}

	return result
}

// SQLType converts Go types to SQL types (uses postgres as default for backward compatibility)
func SQLType(typeStr string) string {
	return SQLTypeForDialect(typeStr, "postgres")
}

// SQLFieldType returns the SQL type for a field, respecting @gometa:db type annotations
// This function takes a field interface and extracts the type from annotations or falls back to the Go type
func SQLFieldType(field interface{}, dialect string) string {
	// Use reflection to get the field's annotations and type
	v := reflect.ValueOf(field)

	// Handle struct fields
	if v.Kind() == reflect.Struct {
		// Try to get Annotations map
		annotationsField := v.FieldByName("Annotations")
		if annotationsField.IsValid() && annotationsField.Kind() == reflect.Map {
			// Look for "db.type" annotation
			dbTypeKey := reflect.ValueOf("db.type")
			dbTypeVal := annotationsField.MapIndex(dbTypeKey)
			if dbTypeVal.IsValid() && dbTypeVal.Elem().Kind() == reflect.String {
				// Found custom type annotation, return it directly
				return dbTypeVal.Elem().String()
			}
		}

		// No custom type found, use the Go type
		typeField := v.FieldByName("Type")
		if typeField.IsValid() && typeField.Kind() == reflect.String {
			goType := typeField.String()
			return SQLTypeForDialect(goType, dialect)
		}
	}

	// Fallback: treat as type string
	if v.Kind() == reflect.String {
		return SQLTypeForDialect(v.String(), dialect)
	}

	return "TEXT"
}

// SQLTypeForDialect converts Go types to SQL types for a specific database dialect
func SQLTypeForDialect(typeStr string, dialect string) string {
	// Normalize dialect
	if dialect == "" {
		dialect = "sqlite"
	}

	var typeMap map[string]string

	switch dialect {
	case "sqlite":
		typeMap = map[string]string{
			"string":    "TEXT",
			"int":       "INTEGER",
			"int64":     "INTEGER",
			"float":     "REAL",
			"float64":   "REAL",
			"bool":      "INTEGER", // SQLite uses INTEGER for boolean (0 or 1)
			"time.Time": "TEXT",    // SQLite stores timestamps as TEXT
			"[]string":  "TEXT",    // SQLite doesn't have native array, store as JSON
			"[]int":     "TEXT",
			"map":       "TEXT", // SQLite stores JSON as TEXT
			"uuid":      "TEXT",
			"json":      "TEXT",
		}
	case "postgres", "postgresql":
		typeMap = map[string]string{
			"string":    "VARCHAR(255)",
			"int":       "INTEGER",
			"int64":     "BIGINT",
			"float":     "DECIMAL(10,2)",
			"float64":   "DECIMAL(10,2)",
			"bool":      "BOOLEAN",
			"time.Time": "TIMESTAMP",
			"[]string":  "TEXT[]",
			"[]int":     "INTEGER[]",
			"map":       "JSONB",
			"uuid":      "UUID",
			"json":      "JSONB",
		}
	case "mysql":
		typeMap = map[string]string{
			"string":    "VARCHAR(255)",
			"int":       "INT",
			"int64":     "BIGINT",
			"float":     "DECIMAL(10,2)",
			"float64":   "DECIMAL(10,2)",
			"bool":      "BOOLEAN",
			"time.Time": "TIMESTAMP",
			"[]string":  "JSON",
			"[]int":     "JSON",
			"map":       "JSON",
			"uuid":      "VARCHAR(36)",
			"json":      "JSON",
		}
	default:
		// Default to postgres
		return SQLTypeForDialect(typeStr, "postgres")
	}

	// Check if it's an array type
	if strings.HasPrefix(typeStr, "[]") {
		elemType := strings.TrimPrefix(typeStr, "[]")
		if sqlType, ok := typeMap["[]"+elemType]; ok {
			return sqlType
		}
		// Dialect-specific default for arrays
		if dialect == "sqlite" || dialect == "mysql" {
			return "TEXT"
		}
		return "TEXT[]"
	}

	if sqlType, ok := typeMap[typeStr]; ok {
		return sqlType
	}

	// Default to TEXT for unknown types
	return "TEXT"
}

// SQLPlaceholder returns the SQL placeholder for the given dialect and position
// SQLite uses ?, PostgreSQL uses $1, $2, etc., MySQL uses ?
func SQLPlaceholder(dialect string, position int) string {
	switch dialect {
	case "postgres", "postgresql":
		return fmt.Sprintf("$%d", position)
	case "sqlite", "mysql":
		return "?"
	default:
		return "?"
	}
}

// SQLPrimaryKey returns the primary key definition for the given dialect
func SQLPrimaryKey(dialect string) string {
	switch dialect {
	case "sqlite":
		return "INTEGER PRIMARY KEY AUTOINCREMENT"
	case "postgres", "postgresql":
		return "BIGSERIAL PRIMARY KEY"
	case "mysql":
		return "BIGINT AUTO_INCREMENT PRIMARY KEY"
	default:
		return "INTEGER PRIMARY KEY AUTOINCREMENT"
	}
}

// SQLTimestampType returns the timestamp type and default value for the given dialect
func SQLTimestampType(dialect string, withDefault bool) string {
	switch dialect {
	case "sqlite":
		if withDefault {
			return "TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP"
		}
		return "TEXT NOT NULL"
	case "postgres", "postgresql":
		if withDefault {
			return "TIMESTAMP NOT NULL DEFAULT NOW()"
		}
		return "TIMESTAMP NOT NULL"
	case "mysql":
		if withDefault {
			return "TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP"
		}
		return "TIMESTAMP NOT NULL"
	default:
		if withDefault {
			return "TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP"
		}
		return "TEXT NOT NULL"
	}
}

// JSONTag creates a JSON struct tag
func JSONTag(fieldName string, omitempty bool) string {
	tag := ToSnakeCase(fieldName)
	if omitempty {
		tag += ",omitempty"
	}
	return fmt.Sprintf("`json:\"%s\"`", tag)
}

// DBTag creates a database struct tag
func DBTag(fieldName string) string {
	return fmt.Sprintf("`db:\"%s\"`", ToSnakeCase(fieldName))
}

// ValidationTag creates a validation struct tag
func ValidationTag(rules string) string {
	if rules == "" {
		return ""
	}
	return fmt.Sprintf("`validate:\"%s\"`", rules)
}

// StructTag creates a complete struct tag
func StructTag(tags map[string]interface{}) string {
	if len(tags) == 0 {
		return ""
	}

	parts := make([]string, 0, len(tags))
	for key, value := range tags {
		parts = append(parts, fmt.Sprintf("%s:\"%v\"", key, value))
	}

	return "`" + strings.Join(parts, " ") + "`"
}

// GoDefaultValue returns the default value for a Go type
func GoDefaultValue(goType string) string {
	defaults := map[string]string{
		"string":  `""`,
		"int":     "0",
		"int64":   "0",
		"float64": "0.0",
		"bool":    "false",
	}

	if def, ok := defaults[goType]; ok {
		return def
	}

	return "nil"
}

// Indent indents each line of text by the specified number of spaces
func Indent(spaces int, text string) string {
	indent := strings.Repeat(" ", spaces)
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = indent + line
		}
	}
	return strings.Join(lines, "\n")
}

// Dedent removes common leading whitespace from each line
func Dedent(text string) string {
	lines := strings.Split(text, "\n")

	// Find minimum indent
	minIndent := -1
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		if minIndent == -1 || indent < minIndent {
			minIndent = indent
		}
	}

	if minIndent <= 0 {
		return text
	}

	// Remove common indent
	for i, line := range lines {
		if len(line) >= minIndent {
			lines[i] = line[minIndent:]
		}
	}

	return strings.Join(lines, "\n")
}

// Comment wraps text in a block comment
func Comment(text string) string {
	return "/*\n" + text + "\n*/"
}

// LineComment adds line comment prefix to each line
func LineComment(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = "// " + line
	}
	return strings.Join(lines, "\n")
}

// ToString converts any value to string
func ToString(v interface{}) string {
	return fmt.Sprintf("%v", v)
}

// ToInt converts a value to int
func ToInt(v interface{}) int {
	switch val := v.(type) {
	case int:
		return val
	case int64:
		return int(val)
	case float64:
		return int(val)
	case string:
		var i int
		_, _ = fmt.Sscanf(val, "%d", &i)
		return i
	default:
		return 0
	}
}

// Default returns the default value if the value is empty
func Default(defaultValue, value interface{}) interface{} {
	if value == nil || value == "" {
		return defaultValue
	}
	return value
}

// Add adds two integers
func Add(a, b int) int {
	return a + b
}

// Sub subtracts b from a
func Sub(a, b int) int {
	return a - b
}

// Mul multiplies two integers
func Mul(a, b int) int {
	return a * b
}

// Div divides a by b
func Div(a, b int) int {
	if b == 0 {
		return 0
	}
	return a / b
}

// Mod returns the modulo of a and b
func Mod(a, b int) int {
	if b == 0 {
		return 0
	}
	return a % b
}

// Dict creates a map from alternating key-value pairs
func Dict(values ...interface{}) (map[string]interface{}, error) {
	if len(values)%2 != 0 {
		return nil, errors.NewInvalidInput("dict arguments", "requires even number of arguments").
			WithContext("arg_count", len(values)).
			WithModule("template").
			WithOperation("Dict")
	}

	dict := make(map[string]interface{}, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		key, ok := values[i].(string)
		if !ok {
			return nil, errors.NewInvalidInput("dict key", "keys must be strings").
				WithContext("key_index", i).
				WithContext("key_type", fmt.Sprintf("%T", values[i])).
				WithModule("template").
				WithOperation("Dict")
		}
		dict[key] = values[i+1]
	}

	return dict, nil
}

// Helper functions

func splitWords(s string) []string {
	// Split by non-alphanumeric characters
	re := regexp.MustCompile(`[^a-zA-Z0-9]+`)
	parts := re.Split(s, -1)

	words := make([]string, 0)
	for _, part := range parts {
		if part != "" {
			words = append(words, part)
		}
	}

	return words
}

func isVowel(r rune) bool {
	vowels := "aeiouAEIOU"
	return strings.ContainsRune(vowels, r)
}

func matchCase(original, replacement string) string {
	if len(original) == 0 {
		return replacement
	}

	if unicode.IsUpper(rune(original[0])) {
		return strings.Title(replacement)
	}

	return replacement
}

// IsStandardField checks if a field name is a standard model field (ID, CreatedAt, UpdatedAt)
// These fields are automatically added by GoMeta and should be excluded from custom field lists
func IsStandardField(fieldName string) bool {
	standardFields := map[string]bool{
		"ID":         true,
		"id":         true,
		"Id":         true,
		"CreatedAt":  true,
		"created_at": true,
		"Createdat":  true,
		"UpdatedAt":  true,
		"updated_at": true,
		"Updatedat":  true,
	}
	return standardFields[fieldName]
}

// IsRelationshipField checks if a field is a GORM relationship field
// Relationship fields should be excluded from DTOs to avoid circular dependencies
func IsRelationshipField(field interface{}) bool {
	// Use reflection to get field information
	v := reflect.ValueOf(field)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return false
	}

	// Get the Tags field from FieldDefinition
	tagsField := v.FieldByName("Tags")
	if !tagsField.IsValid() || tagsField.Kind() != reflect.Map {
		return false
	}

	// Look for GORM relationship tags
	gormKey := reflect.ValueOf("gorm")
	gormVal := tagsField.MapIndex(gormKey)
	if !gormVal.IsValid() {
		return false
	}

	gormTag := gormVal.String()
	if gormTag == "" {
		return false
	}

	// Check for relationship keywords in GORM tag
	relationshipKeywords := []string{
		"foreignKey:",
		"references:",
		"many2many:",
		"polymorphic:",
		"polymorphicValue:",
		"joinForeignKey:",
		"joinReferences:",
	}

	for _, keyword := range relationshipKeywords {
		if strings.Contains(gormTag, keyword) {
			return true
		}
	}

	return false
}

// NonStandardFieldIndex returns the index of a field among non-standard fields only
// This is useful for generating SQL placeholders in INSERT statements
// Example: If fields are [ID, Title, Content, Author, CreatedAt, UpdatedAt]
// NonStandardFieldIndex(fields, 1) returns 0 (Title is first non-standard)
// NonStandardFieldIndex(fields, 2) returns 1 (Content is second non-standard)
func NonStandardFieldIndex(fields interface{}, currentIndex int) int {
	// Type assertion to get slice of fields
	var fieldNames []string

	switch v := fields.(type) {
	case []string:
		fieldNames = v
	case []interface{}:
		for _, f := range v {
			if name, ok := f.(string); ok {
				fieldNames = append(fieldNames, name)
			} else if fieldStruct, ok := f.(map[string]interface{}); ok {
				if name, ok := fieldStruct["Name"].(string); ok {
					fieldNames = append(fieldNames, name)
				}
			}
		}
	default:
		return -1
	}

	if currentIndex < 0 || currentIndex >= len(fieldNames) {
		return -1
	}

	// Count non-standard fields before current index
	count := 0
	for i := 0; i < currentIndex; i++ {
		if !IsStandardField(fieldNames[i]) {
			count++
		}
	}

	return count
}

// CountNonStandardFields counts the number of non-standard fields in a struct
func CountNonStandardFields(fields interface{}) int {
	count := 0

	// Use reflection to handle any slice type
	v := reflect.ValueOf(fields)
	if v.Kind() != reflect.Slice {
		return 0
	}

	// Count non-standard fields
	for i := 0; i < v.Len(); i++ {
		item := v.Index(i)

		// Try to get the Name field from struct
		if item.Kind() == reflect.Struct {
			nameField := item.FieldByName("Name")
			if nameField.IsValid() && nameField.Kind() == reflect.String {
				fieldName := nameField.String()
				if !IsStandardField(fieldName) {
					count++
				}
			}
		} else if item.Kind() == reflect.Map {
			// Handle map[string]interface{} case
			nameVal := item.MapIndex(reflect.ValueOf("Name"))
			if nameVal.IsValid() && nameVal.Elem().Kind() == reflect.String {
				fieldName := nameVal.Elem().String()
				if !IsStandardField(fieldName) {
					count++
				}
			}
		} else if item.Kind() == reflect.String {
			// Handle []string case
			fieldName := item.String()
			if !IsStandardField(fieldName) {
				count++
			}
		}
	}

	return count
}

// NonStandardFieldsBefore counts the number of non-standard fields before the given index
// This is used in templates to correctly number SQL placeholders
func NonStandardFieldsBefore(fields interface{}, beforeIndex int) int {
	count := 0

	// Use reflection to handle any slice type
	v := reflect.ValueOf(fields)
	if v.Kind() != reflect.Slice {
		return 0
	}

	// Count non-standard fields before the given index
	for i := 0; i < beforeIndex && i < v.Len(); i++ {
		item := v.Index(i)

		// Try to get the Name field from struct
		if item.Kind() == reflect.Struct {
			nameField := item.FieldByName("Name")
			if nameField.IsValid() && nameField.Kind() == reflect.String {
				fieldName := nameField.String()
				if !IsStandardField(fieldName) {
					count++
				}
			}
		} else if item.Kind() == reflect.Map {
			// Handle map[string]interface{} case
			nameVal := item.MapIndex(reflect.ValueOf("Name"))
			if nameVal.IsValid() && nameVal.Elem().Kind() == reflect.String {
				fieldName := nameVal.Elem().String()
				if !IsStandardField(fieldName) {
					count++
				}
			}
		}
	}

	return count
}

// SQLInsertPlaceholders generates SQL placeholder string for INSERT VALUES clause
// For PostgreSQL: returns ", $3, $4, $5" (starting from position 3 after ID and timestamps)
// For SQLite/MySQL: returns ", ?, ?, ?"
// This properly counts only non-standard fields
func SQLInsertPlaceholders(dialect string, fields interface{}, startPosition int) string {
	// Extract field names using reflection
	var fieldNames []string

	// Use reflection to handle any slice type
	v := reflect.ValueOf(fields)
	if v.Kind() == reflect.Slice {
		for i := 0; i < v.Len(); i++ {
			item := v.Index(i)

			// Handle pointer types by dereferencing
			if item.Kind() == reflect.Ptr {
				item = item.Elem()
			}

			// Try to get the Name field
			if item.Kind() == reflect.Struct {
				nameField := item.FieldByName("Name")
				if nameField.IsValid() && nameField.Kind() == reflect.String {
					fieldNames = append(fieldNames, nameField.String())
				}
			} else if item.Kind() == reflect.Map {
				// Handle map[string]interface{} case
				nameVal := item.MapIndex(reflect.ValueOf("Name"))
				if nameVal.IsValid() && nameVal.Elem().Kind() == reflect.String {
					fieldNames = append(fieldNames, nameVal.Elem().String())
				}
			} else if item.Kind() == reflect.String {
				// Handle []string case
				fieldNames = append(fieldNames, item.String())
			}
		}
	}

	// Count non-standard, non-relationship fields and generate placeholders
	var placeholders []string
	position := startPosition

	// We need to check against the original fields to determine relationships
	v2 := reflect.ValueOf(fields)
	for i, name := range fieldNames {
		if !IsStandardField(name) {
			// Check if this is a relationship field
			isRel := false
			if v2.Kind() == reflect.Slice && i < v2.Len() {
				field := v2.Index(i)
				if field.Kind() == reflect.Ptr {
					field = field.Elem()
				}
				if field.Kind() == reflect.Struct {
					isRel = IsRelationshipField(field.Interface())
				}
			}

			if !isRel {
				placeholder := SQLPlaceholder(dialect, position)
				placeholders = append(placeholders, placeholder)
				position++
			}
		}
	}

	if len(placeholders) == 0 {
		return ""
	}

	// Return with leading comma and space
	return ", " + strings.Join(placeholders, ", ")
}

// IsPascalCase checks if a string is in PascalCase
func IsPascalCase(s string) bool {
	if s == "" {
		return false
	}

	// Check if first character is uppercase
	if !unicode.IsUpper(rune(s[0])) {
		return false
	}

	// Check if it doesn't contain underscores or hyphens
	if strings.Contains(s, "_") || strings.Contains(s, "-") {
		return false
	}

	// Check if it has at least one lowercase letter (to distinguish from all caps)
	hasLower := false
	for _, r := range s {
		if unicode.IsLower(r) {
			hasLower = true
			break
		}
	}

	return hasLower
}

// QualifyDomainType adds domain package prefix to domain types
func QualifyDomainType(typeName string) string {
	// Handle pointer types
	if strings.HasPrefix(typeName, "*") {
		baseType := strings.TrimPrefix(typeName, "*")
		if IsPascalCase(baseType) && !IsBuiltinType(baseType) {
			return "*domain." + baseType
		}
		return typeName
	}

	// Handle slice types
	if strings.HasPrefix(typeName, "[]") {
		baseType := strings.TrimPrefix(typeName, "[]")
		if IsPascalCase(baseType) && !IsBuiltinType(baseType) {
			return "[]domain." + baseType
		}
		return typeName
	}

	// Handle regular types
	if IsPascalCase(typeName) && !IsBuiltinType(typeName) {
		return "domain." + typeName
	}

	return typeName
}

// IsBuiltinType checks if a type is a Go builtin type
func IsBuiltinType(typeName string) bool {
	builtinTypes := map[string]bool{
		"bool":       true,
		"string":     true,
		"int":        true,
		"int8":       true,
		"int16":      true,
		"int32":      true,
		"int64":      true,
		"uint":       true,
		"uint8":      true,
		"uint16":     true,
		"uint32":     true,
		"uint64":     true,
		"uintptr":    true,
		"byte":       true,
		"rune":       true,
		"float32":    true,
		"float64":    true,
		"complex64":  true,
		"complex128": true,
		"error":      true,
		"Time":       true, // time.Time
	}

	return builtinTypes[typeName]
}

// HasGormTag checks if a field has a specific GORM tag
func HasGormTag(field interface{}, tagName string) bool {
	// Use reflection to get field tags
	v := reflect.ValueOf(field)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return false
	}

	// Try to find Tags field
	tagsField := v.FieldByName("Tags")
	if !tagsField.IsValid() {
		return false
	}

	tags := tagsField.String()
	if tags == "" {
		return false
	}

	// Parse GORM tags
	gormTag := ExtractTag(tags, "gorm")
	if gormTag == "" {
		return false
	}

	// Check if the specific tag is present
	gormParts := strings.Split(gormTag, ";")
	for _, part := range gormParts {
		part = strings.TrimSpace(part)
		if part == tagName {
			return true
		}
		// Check for tags with values like "type:varchar(255)"
		if strings.HasPrefix(part, tagName+":") {
			return true
		}
		// Check for composite tags like "uniqueIndex"
		if strings.Contains(part, tagName) {
			return true
		}
	}

	return false
}

// GetGormType extracts the type from GORM tags or returns default SQL type
func GetGormType(field interface{}, dialect string) string {
	// Use reflection to get field information
	v := reflect.ValueOf(field)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return "TEXT" // Default
	}

	// Get the field type
	typeField := v.FieldByName("Type")
	if !typeField.IsValid() {
		return "TEXT"
	}
	fieldType := typeField.String()

	// Try to get GORM type from tags
	tagsField := v.FieldByName("Tags")
	if tagsField.IsValid() {
		tags := tagsField.String()
		gormTag := ExtractTag(tags, "gorm")
		if gormTag != "" {
			// Look for type: specification
			gormParts := strings.Split(gormTag, ";")
			for _, part := range gormParts {
				part = strings.TrimSpace(part)
				if strings.HasPrefix(part, "type:") {
					typeSpec := strings.TrimPrefix(part, "type:")
					// Convert to appropriate dialect
					return ConvertTypeToDialect(typeSpec, dialect)
				}
			}
		}
	}

	// Return default type based on Go type
	return GetDefaultSQLType(fieldType, dialect)
}

// ExtractTag extracts a specific tag value from struct tags
func ExtractTag(tags string, tagName string) string {
	// Parse struct tags
	parts := strings.Fields(tags)
	for _, part := range parts {
		if strings.HasPrefix(part, tagName+":") {
			value := strings.TrimPrefix(part, tagName+":")
			// Remove quotes if present
			value = strings.Trim(value, `"`)
			return value
		}
	}
	return ""
}

// ConvertTypeToDialect converts a GORM type to specific SQL dialect
func ConvertTypeToDialect(typeSpec string, dialect string) string {
	// Remove any size specifications for processing
	baseType := strings.ToUpper(typeSpec)
	if idx := strings.Index(baseType, "("); idx > 0 {
		baseType = baseType[:idx]
	}

	switch dialect {
	case "sqlite", "sqlite3":
		// SQLite type mappings
		switch baseType {
		case "VARCHAR", "CHAR", "TEXT", "CLOB":
			return "TEXT"
		case "BOOLEAN", "BOOL":
			return "BOOLEAN"
		case "INTEGER", "INT", "BIGINT", "SMALLINT", "TINYINT":
			return "INTEGER"
		case "REAL", "DOUBLE", "FLOAT", "DECIMAL", "NUMERIC":
			return "REAL"
		case "DATETIME", "TIMESTAMP", "DATE", "TIME":
			return "DATETIME"
		case "BLOB", "BINARY", "VARBINARY":
			return "BLOB"
		default:
			if strings.Contains(strings.ToUpper(typeSpec), "VARCHAR") {
				return "TEXT"
			}
			return typeSpec // Keep original if unknown
		}
	case "postgres", "postgresql":
		// PostgreSQL supports most standard types
		return typeSpec
	case "mysql":
		// MySQL supports most standard types
		return typeSpec
	default:
		return typeSpec
	}
}

// GetDefaultSQLType returns default SQL type based on Go type
func GetDefaultSQLType(goType string, dialect string) string {
	// Clean the type
	goType = strings.TrimPrefix(goType, "*")
	goType = strings.TrimPrefix(goType, "[]")

	switch goType {
	case "string":
		if dialect == "sqlite" || dialect == "sqlite3" {
			return "TEXT"
		}
		return "VARCHAR(255)"
	case "int", "int32", "int64", "uint", "uint32", "uint64":
		if dialect == "sqlite" || dialect == "sqlite3" {
			return "INTEGER"
		}
		return "INTEGER"
	case "float32", "float64":
		if dialect == "sqlite" || dialect == "sqlite3" {
			return "REAL"
		}
		return "DECIMAL(10,2)"
	case "bool":
		if dialect == "sqlite" || dialect == "sqlite3" {
			return "BOOLEAN"
		}
		return "BOOLEAN"
	case "time.Time", "Time":
		if dialect == "sqlite" || dialect == "sqlite3" {
			return "DATETIME"
		}
		return "TIMESTAMP"
	default:
		if dialect == "sqlite" || dialect == "sqlite3" {
			return "TEXT"
		}
		return "TEXT"
	}
}

// Seq generates a sequence of integers from start to end (exclusive)
func Seq(start, end int) []int {
	if start >= end {
		return []int{}
	}

	result := make([]int, end-start)
	for i := range result {
		result[i] = start + i
	}
	return result
}

// FormatSnakeCase properly converts snake_case to PascalCase for function names
func FormatSnakeCase(name string) string {
	parts := strings.Split(name, "_")
	result := ""
	for _, part := range parts {
		if part != "" {
			result += strings.Title(part)
		}
	}
	return result
}

// Set sets a value in a map and returns an empty string (useful in templates for side effects)
func Set(m map[string]interface{}, key string, value interface{}) string {
	m[key] = value
	return ""
}
