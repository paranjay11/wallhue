package catalog

import "errors"

// ProductFilter describes a product listing query. Zero values mean
// "do not filter on this".
type ProductFilter struct {
	CategorySlug   string
	Kind           ProductKind
	Color          string
	Material       string
	Query          string
	MaxPriceCents  int64
	Sort           string // "name", "price_asc", "price_desc"
	Limit, Offset  int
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
	return ProductPage{Items: []Product{}, Total: 0}
}

func (s *Service) GetProduct(id string) (Product, error) {
	return Product{}, ErrNotFound
}

func (s *Service) SimilarProducts(id string) ([]Product, error) {
	return nil, ErrNotFound
}

func (s *Service) ListCategories() []Category {
	return nil
}

func (s *Service) ListRoomScenes() []RoomScene {
	return nil
}

func (s *Service) GetRoomScene(id string) (RoomScene, error) {
	return RoomScene{}, ErrNotFound
}

func (s *Service) CreateCollection(name string) (Collection, error) {
	return Collection{}, errors.New("not implemented")
}

func (s *Service) ListCollections() []Collection {
	return nil
}

func (s *Service) GetCollection(id string) (Collection, error) {
	return Collection{}, ErrNotFound
}

func (s *Service) AddToCollection(collectionID, productID, variantID string) (Collection, error) {
	return Collection{}, ErrNotFound
}

func (s *Service) CreateCart() Cart {
	return Cart{}
}

func (s *Service) GetCart(id string) (Cart, error) {
	return Cart{}, ErrNotFound
}

func (s *Service) AddToCart(cartID, productID, variantID string, quantity int) (Cart, error) {
	return Cart{}, ErrNotFound
}

func (s *Service) UpdateCartItem(cartID, variantID string, quantity int) (Cart, error) {
	return Cart{}, ErrNotFound
}

func (s *Service) RemoveFromCart(cartID, variantID string) (Cart, error) {
	return Cart{}, ErrNotFound
}

func (s *Service) Checkout(cartID string) (Order, error) {
	return Order{}, ErrNotFound
}

func (s *Service) GetOrder(id string) (Order, error) {
	return Order{}, ErrNotFound
}
