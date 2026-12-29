package contract

// CatalogProduct is something we sell, as the Office sees it: the seller app's Product, sold or not, and its supply.
type CatalogProduct struct {
	ID       string        `json:"id" format:"uuid"`
	Name     string        `json:"name"`
	Price    int64         `json:"price" doc:"Rupiah"`
	ImageURL string        `json:"imageUrl,omitempty"`
	Sold     bool          `json:"sold" doc:"In the seller app now"`
	Items    []CatalogItem `json:"items" nullable:"false" doc:"The supply that goes in it"`
}

type CatalogItem struct {
	ID   string `json:"id" format:"uuid"`
	Name string `json:"name"`
	Icon string `json:"icon,omitempty"`
}

type CatalogOutput struct {
	Body struct {
		Products []CatalogProduct `json:"products" nullable:"false" doc:"Sold ones first, most popular on top"`
	}
}

type CatalogProductOutput struct {
	Body CatalogProduct
}

// CatalogChange is all of a product, saved at once. A sold order keeps the price it had.
type CatalogChange struct {
	Name     string   `json:"name" minLength:"1" maxLength:"60"`
	Price    int64    `json:"price" minimum:"1" maximum:"10000000" doc:"Rupiah: what sellers charge from now on"`
	ImageURL string   `json:"imageUrl,omitempty" maxLength:"1000" doc:"From POST /files (purpose product_image), or the one it has"`
	Sold     bool     `json:"sold" doc:"false: it leaves the seller app, and stays in old orders"`
	Items    []string `json:"items,omitempty" nullable:"false" maxItems:"100" format:"uuid" doc:"The supply that goes in it; left out of a change: as it was"`
}

type CreateProductInput struct {
	Tenant string `path:"tenant"`
	Body   CatalogChange
}

type UpdateProductInput struct {
	Tenant string `path:"tenant"`
	ID     string `path:"id" format:"uuid"`
	Body   CatalogChange
}
