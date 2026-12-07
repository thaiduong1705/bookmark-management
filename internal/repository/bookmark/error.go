package bookmark

// uniqueConstraints maps unique constraints of the bookmarks table to the duplicated field.
var uniqueConstraints = map[string]string{
	"uni_bookmarks_code": "Code",
}
