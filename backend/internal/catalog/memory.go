package catalog

import (
	"math"
	"sync"
	"time"
)

// MemoryStore is an in-memory Store seeded with Crate & Barrel-style
// catalog data. It is safe for concurrent use.
type MemoryStore struct {
	mu          sync.RWMutex
	categories  []Category
	products    []Product
	roomScenes  []RoomScene
	collections map[string]*Collection
	carts       map[string]*cartRecord
	orders      map[string]Order
}

type cartRecord struct {
	id    string
	items []CartItem
}

// NewMemoryStore returns a seeded store.
func NewMemoryStore() *MemoryStore {
	m := &MemoryStore{
		collections: map[string]*Collection{},
		carts:       map[string]*cartRecord{},
		orders:      map[string]Order{},
	}
	m.seed()
	return m
}

func (m *MemoryStore) seed() {
	m.categories = []Category{
		{ID: "cat-living", Slug: "living-room-furniture", Name: "Living Room Furniture"},
		{ID: "cat-decor", Slug: "decor", Name: "Decor"},
		{ID: "cat-texture", Slug: "paint-textures", Name: "Paint & Textures"},
	}

	m.roomScenes = []RoomScene{
		{
			ID: "rs-living", Slug: "modern-living-room", Name: "Modern Living Room",
			Style:      "Modern",
			ImageURL:   "https://cdn.wallhue.local/rooms/modern-living-room.jpg",
			ProductIDs: []string{"p-sofa", "p-vase"},
		},
		{
			ID: "rs-reading", Slug: "warm-reading-corner", Name: "Warm Reading Corner",
			Style:      "Warm Minimal",
			ImageURL:   "https://cdn.wallhue.local/rooms/warm-reading-corner.jpg",
			ProductIDs: []string{"p-chair", "p-limewash"},
		},
	}

	m.products = []Product{
		{
			ID: "p-sofa", Slug: "avalon-upholstered-sofa", Name: "Avalon Upholstered Sofa",
			Kind: KindFurniture, CategoryID: "cat-living",
			Description: "A deep-seated three-seat sofa with a relaxed modern silhouette.",
			Material:    "Linen",
			Images: []Image{
				{URL: "https://cdn.wallhue.local/products/avalon-sofa-oatmeal.jpg", AltText: "Avalon sofa in Oatmeal linen"},
				{URL: "https://cdn.wallhue.local/products/avalon-sofa-slate.jpg", AltText: "Avalon sofa in Slate linen"},
			},
			Variants: []Variant{
				{ID: "v-sofa-oat", ProductID: "p-sofa", Name: "Oatmeal", Color: "#E4D5B7", ColorName: "Oatmeal", SKU: "AVAL-SOF-OAT", PriceCents: 179900, InStock: true},
				{ID: "v-sofa-slate", ProductID: "p-sofa", Name: "Slate", Color: "#5B6770", ColorName: "Slate", SKU: "AVAL-SOF-SLT", PriceCents: 179900, InStock: true},
			},
			RoomSceneIDs: []string{"rs-living"},
			ModelUSDZ:    "https://cdn.wallhue.local/models/avalon-sofa.usdz",
			ModelGLB:     "https://cdn.wallhue.local/models/avalon-sofa.glb",
		},
		{
			ID: "p-chair", Slug: "marlow-lounge-chair", Name: "Marlow Lounge Chair",
			Kind: KindFurniture, CategoryID: "cat-living",
			Description: "A curved lounge chair in full-grain leather.",
			Material:    "Leather",
			Images: []Image{
				{URL: "https://cdn.wallhue.local/products/marlow-chair-cognac.jpg", AltText: "Marlow chair in Cognac leather"},
			},
			Variants: []Variant{
				{ID: "v-chair-cognac", ProductID: "p-chair", Name: "Cognac", Color: "#9A5B33", ColorName: "Cognac", SKU: "MAR-CHR-CGN", PriceCents: 89900, InStock: true},
				{ID: "v-chair-black", ProductID: "p-chair", Name: "Black", Color: "#2B2B2B", ColorName: "Black", SKU: "MAR-CHR-BLK", PriceCents: 84900, InStock: false},
			},
			RoomSceneIDs: []string{"rs-reading"},
			ModelUSDZ:    "https://cdn.wallhue.local/models/marlow-chair.usdz",
			ModelGLB:     "https://cdn.wallhue.local/models/marlow-chair.glb",
		},
		{
			ID: "p-vase", Slug: "halo-ceramic-vase", Name: "Halo Ceramic Vase",
			Kind: KindDecor, CategoryID: "cat-decor",
			Description: "A hand-glazed stoneware vase with a matte finish.",
			Material:    "Ceramic",
			Images: []Image{
				{URL: "https://cdn.wallhue.local/products/halo-vase-white.jpg", AltText: "Halo vase in White"},
			},
			Variants: []Variant{
				{ID: "v-vase-white", ProductID: "p-vase", Name: "White", Color: "#F4F1EA", ColorName: "White", SKU: "HAL-VAS-WHT", PriceCents: 4900, InStock: true},
				{ID: "v-vase-terra", ProductID: "p-vase", Name: "Terracotta", Color: "#B4552D", ColorName: "Terracotta", SKU: "HAL-VAS-TRC", PriceCents: 4900, InStock: true},
			},
			RoomSceneIDs: []string{"rs-living"},
		},
		{
			ID: "p-pendant", Slug: "aria-rattan-pendant", Name: "Aria Rattan Pendant Light",
			Kind: KindDecor, CategoryID: "cat-decor",
			Description: "A woven rattan pendant that casts warm patterned light.",
			Material:    "Rattan",
			Images: []Image{
				{URL: "https://cdn.wallhue.local/products/aria-pendant-natural.jpg", AltText: "Aria pendant in natural rattan"},
			},
			Variants: []Variant{
				{ID: "v-pendant-nat", ProductID: "p-pendant", Name: "Natural", Color: "#C9A87C", ColorName: "Natural", SKU: "ARIA-PEN-NAT", PriceCents: 15900, InStock: true},
			},
		},
		{
			ID: "p-limewash", Slug: "huebrush-limewash-linen-veil", Name: "Huebrush Limewash Paint - Linen Veil",
			Kind: KindTexture, CategoryID: "cat-texture",
			Description: "A breathable limewash paint with a soft matte texture, sold in 5L tins.",
			Material:    "Limewash",
			Images: []Image{
				{URL: "https://cdn.wallhue.local/products/huebrush-limewash-linen-veil.jpg", AltText: "Limewash wall in Linen Veil"},
			},
			Variants: []Variant{
				{ID: "v-limewash-linen", ProductID: "p-limewash", Name: "Linen Veil 5L", Color: "#EFE6D8", ColorName: "Linen Veil", SKU: "HUE-LMW-LNV-5L", PriceCents: 8900, InStock: true},
			},
			RoomSceneIDs: []string{"rs-reading"},
			TileURL:      "https://cdn.wallhue.local/tiles/limewash-linen-veil-tile.jpg",
		},
		{
			ID: "p-plaster", Slug: "terra-texture-plaster-sandstone", Name: "Terra Texture Plaster - Sandstone",
			Kind: KindTexture, CategoryID: "cat-texture",
			Description: "A tintable mineral plaster finish with a fine sand grain.",
			Material:    "Plaster",
			Images: []Image{
				{URL: "https://cdn.wallhue.local/products/terra-plaster-sandstone.jpg", AltText: "Sandstone plaster wall"},
			},
			Variants: []Variant{
				{ID: "v-plaster-sand", ProductID: "p-plaster", Name: "Sandstone 5L", Color: "#D8C9A9", ColorName: "Sandstone", SKU: "TER-PLS-SND-5L", PriceCents: 12900, InStock: true},
			},
			TileURL: "https://cdn.wallhue.local/tiles/plaster-sandstone-tile.jpg",
		},
		{
			ID: "p-lamp", Slug: "lumen-arc-floor-lamp", Name: "Lumen Arc Floor Lamp",
			Kind: KindDecor, CategoryID: "cat-decor",
			Description: "An arc floor lamp in antique brass with a linen drum shade.",
			Material:    "Brass",
			Images: []Image{
				{URL: "https://cdn.wallhue.local/products/lumen-arc-lamp.jpg", AltText: "Lumen arc floor lamp in antique brass"},
			},
			Variants: []Variant{
				{ID: "v-lamp-brass", ProductID: "p-lamp", Name: "Antique Brass", Color: "#B5893B", ColorName: "Antique Brass", SKU: "LUM-LMP-BRS", PriceCents: 22900, InStock: true},
			},
			RoomSceneIDs: []string{"rs-reading"},
			ModelGLB:     "https://cdn.wallhue.local/models/lumen-arc-lamp.glb",
		},
		{
			ID: "p-mirror", Slug: "ridge-arched-wall-mirror", Name: "Ridge Arched Wall Mirror",
			Kind: KindDecor, CategoryID: "cat-decor",
			Description: "An arched wall mirror with a solid oak frame.",
			Material:    "Oak",
			Images: []Image{
				{URL: "https://cdn.wallhue.local/products/ridge-arched-mirror.jpg", AltText: "Ridge arched wall mirror in oak"},
			},
			Variants: []Variant{
				{ID: "v-mirror-oak", ProductID: "p-mirror", Name: "Natural Oak", Color: "#C9A87C", ColorName: "Natural Oak", SKU: "RDG-MRR-OAK", PriceCents: 34900, InStock: true},
			},
			RoomSceneIDs: []string{"rs-living"},
		},
		{
			ID: "p-silkplaster", Slug: "silk-plaster-pearl-grey", Name: "Silk Plaster - Pearl Grey",
			Kind: KindTexture, CategoryID: "cat-texture",
			Description: "A polished silk-effect plaster with a soft pearlescent sheen, sold in 5L tubs.",
			Material:    "Plaster",
			Images: []Image{
				{URL: "https://cdn.wallhue.local/products/silk-plaster-pearl-grey.jpg", AltText: "Silk plaster wall in Pearl Grey"},
			},
			Variants: []Variant{
				{ID: "v-silk-pearl", ProductID: "p-silkplaster", Name: "Pearl Grey 5L", Color: "#CFCBC4", ColorName: "Pearl Grey", SKU: "SLK-PLS-PRG-5L", PriceCents: 14900, InStock: true},
			},
			TileURL: "https://cdn.wallhue.local/tiles/silk-plaster-pearl-grey-tile.jpg",
		},
		{
			ID: "p-microcement", Slug: "microcement-fog-grey", Name: "Microcement - Fog Grey",
			Kind: KindTexture, CategoryID: "cat-texture",
			Description: "A trowel-applied microcement finish with a matte industrial grain, sold in 5L kits.",
			Material:    "Cement",
			Images: []Image{
				{URL: "https://cdn.wallhue.local/products/microcement-fog-grey.jpg", AltText: "Microcement wall in Fog Grey"},
			},
			Variants: []Variant{
				{ID: "v-micro-fog", ProductID: "p-microcement", Name: "Fog Grey 5L", Color: "#9DA2A6", ColorName: "Fog Grey", SKU: "MIC-CEM-FGG-5L", PriceCents: 15900, InStock: true},
			},
			TileURL: "https://cdn.wallhue.local/tiles/microcement-fog-grey-tile.jpg",
		},
	}
}

func (m *MemoryStore) Categories() []Category {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Category, len(m.categories))
	copy(out, m.categories)
	return out
}

func (m *MemoryStore) Products() []Product {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Product, len(m.products))
	copy(out, m.products)
	return out
}

func (m *MemoryStore) Product(id string) (Product, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, p := range m.products {
		if p.ID == id {
			return p, true
		}
	}
	return Product{}, false
}

func (m *MemoryStore) RoomScenes() []RoomScene {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]RoomScene, len(m.roomScenes))
	copy(out, m.roomScenes)
	return out
}

func (m *MemoryStore) RoomScene(id string) (RoomScene, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, r := range m.roomScenes {
		if r.ID == id {
			return r, true
		}
	}
	return RoomScene{}, false
}

func (m *MemoryStore) CreateCollection(name string) Collection {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := Collection{ID: newID(), Name: name, Items: []CollectionItem{}, CreatedAt: time.Now().UTC()}
	m.collections[c.ID] = &c
	return c
}

func (m *MemoryStore) Collections() []Collection {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Collection, 0, len(m.collections))
	for _, c := range m.collections {
		out = append(out, *c)
	}
	return out
}

func (m *MemoryStore) Collection(id string) (Collection, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, ok := m.collections[id]
	if !ok {
		return Collection{}, false
	}
	return *c, true
}

func (m *MemoryStore) AddToCollection(collectionID, productID, variantID string) (Collection, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.collections[collectionID]
	if !ok {
		return Collection{}, ErrNotFound
	}
	if _, ok := m.lookupVariant(productID, variantID); !ok {
		return Collection{}, ErrNotFound
	}
	c.Items = append(c.Items, CollectionItem{
		ProductID: productID,
		VariantID: variantID,
		AddedAt:   time.Now().UTC(),
	})
	return *c, nil
}

func (m *MemoryStore) CreateCart() Cart {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := newID()
	m.carts[id] = &cartRecord{id: id, items: []CartItem{}}
	return Cart{ID: id, Items: []CartItem{}}
}

func (m *MemoryStore) Cart(id string) (Cart, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rec, ok := m.carts[id]
	if !ok {
		return Cart{}, false
	}
	return cartFromRecord(rec), true
}

func (m *MemoryStore) AddToCart(cartID, productID, variantID string, quantity int) (Cart, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.carts[cartID]
	if !ok {
		return Cart{}, ErrNotFound
	}
	if quantity <= 0 || quantity > MaxCartQuantity {
		return Cart{}, ErrInvalidQuantity
	}
	v, ok := m.lookupVariant(productID, variantID)
	if !ok || !v.InStock {
		return Cart{}, ErrOutOfStock
	}
	p, _ := m.productLocked(productID)
	next := append([]CartItem(nil), rec.items...)
	merged := false
	for i, item := range next {
		if item.VariantID == variantID {
			newQuantity := item.Quantity + quantity
			if newQuantity > MaxCartQuantity {
				return Cart{}, ErrInvalidQuantity
			}
			lineTotal, err := calculateLineTotal(item.UnitPriceCents, newQuantity)
			if err != nil {
				return Cart{}, err
			}
			next[i].Quantity = newQuantity
			next[i].LineTotalCents = lineTotal
			merged = true
			break
		}
	}
	if !merged {
		lineTotal, err := calculateLineTotal(v.PriceCents, quantity)
		if err != nil {
			return Cart{}, err
		}
		next = append(next, CartItem{
			ProductID:      productID,
			VariantID:      variantID,
			Name:           p.Name,
			VariantName:    v.Name,
			UnitPriceCents: v.PriceCents,
			Quantity:       quantity,
			LineTotalCents: lineTotal,
		})
	}
	if err := validateCartTotal(next); err != nil {
		return Cart{}, err
	}
	rec.items = next
	return cartFromRecord(rec), nil
}

func (m *MemoryStore) UpdateCartItem(cartID, variantID string, quantity int) (Cart, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.carts[cartID]
	if !ok {
		return Cart{}, ErrNotFound
	}
	if quantity < 0 || quantity > MaxCartQuantity {
		return Cart{}, ErrInvalidQuantity
	}
	if quantity == 0 {
		return m.removeLocked(cartID, variantID)
	}
	for i, item := range rec.items {
		if item.VariantID == variantID {
			lineTotal, err := calculateLineTotal(item.UnitPriceCents, quantity)
			if err != nil {
				return Cart{}, err
			}
			next := append([]CartItem(nil), rec.items...)
			next[i].Quantity = quantity
			next[i].LineTotalCents = lineTotal
			if err := validateCartTotal(next); err != nil {
				return Cart{}, err
			}
			rec.items = next
			return cartFromRecord(rec), nil
		}
	}
	return Cart{}, ErrNotFound
}

func (m *MemoryStore) RemoveFromCart(cartID, variantID string) (Cart, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.carts[cartID]; !ok {
		return Cart{}, ErrNotFound
	}
	return m.removeLocked(cartID, variantID)
}

func (m *MemoryStore) removeLocked(cartID, variantID string) (Cart, error) {
	rec := m.carts[cartID]
	kept := rec.items[:0]
	found := false
	for _, item := range rec.items {
		if item.VariantID == variantID {
			found = true
			continue
		}
		kept = append(kept, item)
	}
	if !found {
		return Cart{}, ErrNotFound
	}
	rec.items = kept
	return cartFromRecord(rec), nil
}

func (m *MemoryStore) CreateOrder(cartID string) (Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.carts[cartID]
	if !ok {
		return Order{}, ErrNotFound
	}
	if len(rec.items) == 0 {
		return Order{}, ErrNotFound
	}
	c := cartFromRecord(rec)
	o := Order{
		ID:         newID(),
		CartID:     cartID,
		Items:      c.Items,
		TotalCents: c.TotalCents,
		Status:     "placed",
		CreatedAt:  time.Now().UTC(),
	}
	m.orders[o.ID] = o
	rec.items = []CartItem{}
	return o, nil
}

func (m *MemoryStore) Order(id string) (Order, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	o, ok := m.orders[id]
	return o, ok
}

// lookupVariant finds a variant by product and variant ID. Callers hold the
// write lock or only read immutable seed data.
func (m *MemoryStore) lookupVariant(productID, variantID string) (Variant, bool) {
	for _, p := range m.products {
		if p.ID != productID {
			continue
		}
		for _, v := range p.Variants {
			if v.ID == variantID {
				return v, true
			}
		}
	}
	return Variant{}, false
}

// productLocked finds a product by ID without taking any lock. The caller
// must already hold m.mu, since m.Product takes the read lock and would
// deadlock inside a write-locked section.
func (m *MemoryStore) productLocked(id string) (Product, bool) {
	for _, p := range m.products {
		if p.ID == id {
			return p, true
		}
	}
	return Product{}, false
}

func calculateLineTotal(unitPriceCents int64, quantity int) (int64, error) {
	if unitPriceCents < 0 || quantity <= 0 || unitPriceCents > math.MaxInt64/int64(quantity) {
		return 0, ErrInvalidCartTotal
	}
	return unitPriceCents * int64(quantity), nil
}

func validateCartTotal(items []CartItem) error {
	var total int64
	for _, item := range items {
		if item.LineTotalCents < 0 || item.LineTotalCents > math.MaxInt64-total {
			return ErrInvalidCartTotal
		}
		total += item.LineTotalCents
	}
	return nil
}

func cartFromRecord(rec *cartRecord) Cart {
	c := Cart{ID: rec.id, Items: make([]CartItem, len(rec.items))}
	copy(c.Items, rec.items)
	for _, item := range c.Items {
		c.TotalCents += item.LineTotalCents
	}
	return c
}
