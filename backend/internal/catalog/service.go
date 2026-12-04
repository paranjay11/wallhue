package catalog

import (
	"errors"
	"sort"
	"strings"
)

// ProductFilter describes a product listing query. Zero values mean
// "do not filter on this".
type ProductFilter struct {
	CategorySlug  string
	Kind          ProductKind
	Color         string
	Material      string
	Query         string
	MaxPriceCents int64
	Sort          string // "name", "price_asc", "price_desc"
	Limit, Offset int
}

// ProductPage is a page of filtered products plus the total match count.
type ProductPage struct {
	Items  []Product `json:"items"`
	Total  int       `json:"total"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
}

// Service holds the catalog business logic on top of a Store.
type Service struct {
	store Store
}

// NewService returns a Service over the given store.
func NewService(store Store) *Service {
	return &Service{store: store}
}

// Default page size and upper bound for product listings.
const (
	DefaultLimit = 24
	MaxLimit     = 100
)

// RED PHASE: stubs. Every method returns its zero value or ErrNotFound so
// the tests fail for the right reason (behavior missing, not typo).
// The GREEN phase replaces these bodies with real logic.

func (s *Service) ListProducts(f ProductFilter) ProductPage {
	if f.Limit <= 0 {
		f.Limit = DefaultLimit
	}
	if f.Limit > MaxLimit {
		f.Limit = MaxLimit
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	page := ProductPage{Items: []Product{}, Total: 0, Limit: f.Limit, Offset: f.Offset}

	categoryID := ""
	if f.CategorySlug != "" {
		for _, c := range s.store.Categories() {
			if strings.EqualFold(c.Slug, f.CategorySlug) {
				categoryID = c.ID
				break
			}
		}
		if categoryID == "" {
			return page
		}
	}

	var filtered []Product
	for _, p := range s.store.Products() {
		if categoryID != "" && p.CategoryID != categoryID {
			continue
		}
		if f.Kind != "" && p.Kind != f.Kind {
			continue
		}
		if f.Material != "" && !strings.EqualFold(p.Material, f.Material) {
			continue
		}
		if f.Color != "" && !p.HasColor(f.Color) {
			continue
		}
		if f.MaxPriceCents > 0 && p.PriceCents() > f.MaxPriceCents {
			continue
		}
		if f.Query != "" {
			haystack := strings.ToLower(p.Name + " " + p.Description + " " + p.Material)
			if !strings.Contains(haystack, strings.ToLower(f.Query)) {
				continue
			}
		}
		filtered = append(filtered, p)
	}

	page.Total = len(filtered)
	switch f.Sort {
	case "price_desc":
		sort.Slice(filtered, func(i, j int) bool { return filtered[i].PriceCents() > filtered[j].PriceCents() })
	case "price_asc":
		sort.Slice(filtered, func(i, j int) bool { return filtered[i].PriceCents() < filtered[j].PriceCents() })
	default:
		sort.Slice(filtered, func(i, j int) bool { return strings.ToLower(filtered[i].Name) < strings.ToLower(filtered[j].Name) })
	}

	if f.Offset >= page.Total {
		return page
	}
	end := f.Offset + f.Limit
	if end > page.Total {
		end = page.Total
	}
	page.Items = filtered[f.Offset:end]
	return page
}

func (s *Service) GetProduct(id string) (Product, error) {
	p, ok := s.store.Product(id)
	if !ok {
		return Product{}, ErrNotFound
	}
	return p, nil
}

func (s *Service) SimilarProducts(id string) ([]Product, error) {
	p, ok := s.store.Product(id)
	if !ok {
		return nil, ErrNotFound
	}
	var out []Product
	for _, c := range s.store.Products() {
		if c.ID == p.ID || c.CategoryID != p.CategoryID {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

func (s *Service) ListCategories() []Category {
	return s.store.Categories()
}

func (s *Service) ListRoomScenes() []RoomScene {
	return s.store.RoomScenes()
}

func (s *Service) GetRoomScene(id string) (RoomScene, error) {
	r, ok := s.store.RoomScene(id)
	if !ok {
		return RoomScene{}, ErrNotFound
	}
	return r, nil
}

func (s *Service) CreateCollection(name string) (Collection, error) {
	if strings.TrimSpace(name) == "" {
		return Collection{}, errors.New("collection name is required")
	}
	return s.store.CreateCollection(name), nil
}

func (s *Service) ListCollections() []Collection {
	return s.store.Collections()
}

func (s *Service) GetCollection(id string) (Collection, error) {
	c, ok := s.store.Collection(id)
	if !ok {
		return Collection{}, ErrNotFound
	}
	return c, nil
}

func (s *Service) AddToCollection(collectionID, productID, variantID string) (Collection, error) {
	return s.store.AddToCollection(collectionID, productID, variantID)
}

func (s *Service) CreateCart() Cart {
	return s.store.CreateCart()
}

func (s *Service) GetCart(id string) (Cart, error) {
	c, ok := s.store.Cart(id)
	if !ok {
		return Cart{}, ErrNotFound
	}
	return c, nil
}

func (s *Service) AddToCart(cartID, productID, variantID string, quantity int) (Cart, error) {
	if quantity <= 0 || quantity > MaxCartQuantity {
		return Cart{}, ErrInvalidQuantity
	}
	return s.store.AddToCart(cartID, productID, variantID, quantity)
}

func (s *Service) UpdateCartItem(cartID, variantID string, quantity int) (Cart, error) {
	if quantity < 0 || quantity > MaxCartQuantity {
		return Cart{}, ErrInvalidQuantity
	}
	return s.store.UpdateCartItem(cartID, variantID, quantity)
}

func (s *Service) RemoveFromCart(cartID, variantID string) (Cart, error) {
	return s.store.RemoveFromCart(cartID, variantID)
}

func (s *Service) Checkout(cartID string) (Order, error) {
	return s.store.CreateOrder(cartID)
}

func (s *Service) GetOrder(id string) (Order, error) {
	o, ok := s.store.Order(id)
	if !ok {
		return Order{}, ErrNotFound
	}
	return o, nil
}
