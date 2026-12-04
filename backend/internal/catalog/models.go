// Package catalog holds the domain of the Wallhue home decor backend:
// products (furniture, decor, paint textures), room scenes that show
// products in real rooms, collections of saved items, carts and orders.
package catalog

import "time"

// ProductKind distinguishes what a product is. Paint textures are the
// Wallhue-specific kind: they carry a tileable asset instead of a 3D model.
type ProductKind string

const (
	KindFurniture ProductKind = "furniture"
	KindDecor     ProductKind = "decor"
	KindTexture   ProductKind = "texture"
)

type Category struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type Image struct {
	URL     string `json:"url"`
	AltText string `json:"alt_text"`
}

// Variant is one purchasable color and finish of a product.
type Variant struct {
	ID          string `json:"id"`
	ProductID   string `json:"product_id"`
	Name        string `json:"name"`
	Color       string `json:"color"` // hex, e.g. "#F2EAD9"
	ColorName   string `json:"color_name,omitempty"`
	SKU         string `json:"sku"`
	PriceCents  int64  `json:"price_cents"`
	InStock     bool   `json:"in_stock"`
}

type Product struct {
	ID           string      `json:"id"`
	Slug         string      `json:"slug"`
	Name         string      `json:"name"`
	Kind         ProductKind `json:"kind"`
	CategoryID   string      `json:"category_id"`
	Description  string      `json:"description"`
	Material     string      `json:"material"`
	Images       []Image     `json:"images"`
	Variants     []Variant   `json:"variants"`
	RoomSceneIDs []string    `json:"room_scene_ids"`

	// 3D and AR assets for view-in-room features.
	ModelUSDZ string `json:"model_usdz,omitempty"`
	ModelGLB  string `json:"model_glb,omitempty"`

	// Tileable asset for paint/texture products, used by the
	// wall visualization pipeline.
	TileURL string `json:"tile_url,omitempty"`
}

// PriceCents returns the price of the cheapest variant.
func (p Product) PriceCents() int64 {
	if len(p.Variants) == 0 {
		return 0
	}
	min := p.Variants[0].PriceCents
	for _, v := range p.Variants[1:] {
		if v.PriceCents < min {
			min = v.PriceCents
		}
	}
	return min
}

// HasColor reports whether any variant carries the given hex color,
// case-insensitive.
func (p Product) HasColor(hex string) bool {
	for _, v := range p.Variants {
		if equalFold(v.Color, hex) {
			return true
		}
	}
	return false
}

// RoomScene is a photo of a styled room that products appear in,
// the pattern Crate & Barrel product pages use.
type RoomScene struct {
	ID         string   `json:"id"`
	Slug       string   `json:"slug"`
	Name       string   `json:"name"`
	Style      string   `json:"style"`
	ImageURL   string   `json:"image_url"`
	ProductIDs []string `json:"product_ids"`
}

type CollectionItem struct {
	ProductID string    `json:"product_id"`
	VariantID string    `json:"variant_id"`
	AddedAt   time.Time `json:"added_at"`
}

type Collection struct {
	ID        string           `json:"id"`
	Name      string           `json:"name"`
	Items     []CollectionItem `json:"items"`
	CreatedAt time.Time        `json:"created_at"`
}

type CartItem struct {
	ProductID       string `json:"product_id"`
	VariantID       string `json:"variant_id"`
	Name            string `json:"name"`
	VariantName     string `json:"variant_name"`
	UnitPriceCents  int64  `json:"unit_price_cents"`
	Quantity        int    `json:"quantity"`
	LineTotalCents  int64  `json:"line_total_cents"`
}

type Cart struct {
	ID         string     `json:"id"`
	Items      []CartItem `json:"items"`
	TotalCents int64      `json:"total_cents"`
}

type Order struct {
	ID         string     `json:"id"`
	CartID     string     `json:"cart_id"`
	Items      []CartItem `json:"items"`
	TotalCents int64      `json:"total_cents"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
}

// equalFold is strings.EqualFold without importing strings here.
func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
