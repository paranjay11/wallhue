package catalog

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
)

// ErrNotFound is returned when an entity does not exist. The API layer
// maps it to a 404.
var ErrNotFound = errors.New("not found")

// ErrOutOfStock is returned when a cart references a variant that is
// out of stock or unknown.
var ErrOutOfStock = errors.New("variant out of stock or unknown")

// ErrInvalidQuantity rejects negative, zero-add, and excessive cart quantities.
var ErrInvalidQuantity = errors.New("quantity must be between 1 and 99")

// ErrInvalidCartTotal rejects money arithmetic that cannot be represented safely.
var ErrInvalidCartTotal = errors.New("cart total is invalid")

// MaxCartQuantity is the maximum number of units of one variant in a cart.
const MaxCartQuantity = 99

// Store is the persistence boundary. The in-memory implementation backs
// it today; a Postgres implementation slots in behind the same interface.
type Store interface {
	Categories() []Category
	Product(id string) (Product, bool)
	Products() []Product
	RoomScene(id string) (RoomScene, bool)
	RoomScenes() []RoomScene

	CreateCollection(name string) Collection
	Collections() []Collection
	Collection(id string) (Collection, bool)
	AddToCollection(collectionID, productID, variantID string) (Collection, error)

	CreateCart() Cart
	Cart(id string) (Cart, bool)
	AddToCart(cartID, productID, variantID string, quantity int) (Cart, error)
	UpdateCartItem(cartID, variantID string, quantity int) (Cart, error)
	RemoveFromCart(cartID, variantID string) (Cart, error)

	CreateOrder(cartID string) (Order, error)
	Order(id string) (Order, bool)
}

// newID returns a short random hex identifier.
func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
