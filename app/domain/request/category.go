package request

type Category struct {
	Name  string `json:"name" binding:"required"`
	Value string `json:"value" binding:"required"`
	// Description is the category's note, as the app's form sends it.
	Description string `json:"description"`
	// RequireCustomerOrder: a sale of a product in this category names a
	// customer (the app asks for one before it sells).
	RequireCustomerOrder bool `json:"requireCustomerOrder"`
}
