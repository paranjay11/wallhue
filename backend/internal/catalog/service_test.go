package catalog

import (
	"errors"
	"math"
	"testing"
)

func newTestService() *Service {
	return NewService(NewMemoryStore())
}

func TestListProducts_FilterByCategory(t *testing.T) {
	svc := newTestService()

	page := svc.ListProducts(ProductFilter{CategorySlug: "living-room-furniture"})

	if page.Total != 2 {
		t.Fatalf("expected 2 living room products, got %d", page.Total)
	}
	for _, p := range page.Items {
		if p.CategoryID != "cat-living" {
			t.Errorf("product %s in wrong category: %s", p.ID, p.CategoryID)
		}
	}
}

func TestListProducts_FilterByKindTexture(t *testing.T) {
	svc := newTestService()

	page := svc.ListProducts(ProductFilter{Kind: KindTexture})

	if page.Total != 4 {
		t.Fatalf("expected 4 texture products, got %d", page.Total)
	}
	for _, p := range page.Items {
		if p.TileURL == "" {
			t.Errorf("texture product %s has no tile_url", p.ID)
		}
	}
}

func TestListProducts_SearchFindsLimewash(t *testing.T) {
	svc := newTestService()

	page := svc.ListProducts(ProductFilter{Query: "limewash"})

	if page.Total != 1 {
		t.Fatalf("expected 1 product matching limewash, got %d", page.Total)
	}
	if page.Items[0].ID != "p-limewash" {
		t.Errorf("expected p-limewash, got %s", page.Items[0].ID)
	}
}

func TestListProducts_FilterByColorAndMaxPrice(t *testing.T) {
	svc := newTestService()

	page := svc.ListProducts(ProductFilter{Color: "#B4552D", MaxPriceCents: 10000})

	if page.Total != 1 {
		t.Fatalf("expected only the terracotta vase under the price cap, got %d", page.Total)
	}
	if page.Items[0].ID != "p-vase" {
		t.Errorf("expected p-vase, got %s", page.Items[0].ID)
	}
}

func TestListProducts_SortPriceDesc(t *testing.T) {
	svc := newTestService()

	page := svc.ListProducts(ProductFilter{Sort: "price_desc"})

	if len(page.Items) < 2 {
		t.Fatalf("expected multiple products, got %d", len(page.Items))
	}
	if page.Items[0].PriceCents() < page.Items[1].PriceCents() {
		t.Errorf("expected descending prices, got %d before %d",
			page.Items[0].PriceCents(), page.Items[1].PriceCents())
	}
}

func TestListProducts_Pagination(t *testing.T) {
	svc := newTestService()

	page := svc.ListProducts(ProductFilter{Limit: 2, Offset: 2})

	if page.Total != 10 {
		t.Fatalf("expected total 10, got %d", page.Total)
	}
	if len(page.Items) != 2 {
		t.Fatalf("expected 2 items on the page, got %d", len(page.Items))
	}
	if page.Limit != 2 || page.Offset != 2 {
		t.Errorf("echoed limit/offset wrong: %d/%d", page.Limit, page.Offset)
	}
}

func TestGetProduct_NotFound(t *testing.T) {
	svc := newTestService()

	if _, err := svc.GetProduct("does-not-exist"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestSimilarProducts_SameCategory(t *testing.T) {
	svc := newTestService()

	similar, err := svc.SimilarProducts("p-sofa")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(similar) != 1 {
		t.Fatalf("expected 1 similar product, got %d", len(similar))
	}
	if similar[0].ID != "p-chair" {
		t.Errorf("expected p-chair, got %s", similar[0].ID)
	}
}

func TestRoomScenes(t *testing.T) {
	svc := newTestService()

	scenes := svc.ListRoomScenes()
	if len(scenes) != 2 {
		t.Fatalf("expected 2 room scenes, got %d", len(scenes))
	}
	scene, err := svc.GetRoomScene("rs-living")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(scene.ProductIDs) != 2 {
		t.Errorf("expected 2 products in rs-living, got %d", len(scene.ProductIDs))
	}
	if _, err := svc.GetRoomScene("nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestCollectionLifecycle(t *testing.T) {
	svc := newTestService()

	col, err := svc.CreateCollection("Renovation picks")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if col.Name != "Renovation picks" || col.ID == "" {
		t.Fatalf("collection not created correctly: %+v", col)
	}

	col, err = svc.AddToCollection(col.ID, "p-limewash", "v-limewash-linen")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(col.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(col.Items))
	}

	if _, err := svc.AddToCollection(col.ID, "p-limewash", "v-unknown"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound for unknown variant, got %v", err)
	}

	listed := svc.ListCollections()
	if len(listed) != 1 {
		t.Fatalf("expected 1 collection listed, got %d", len(listed))
	}
}

func TestCartLifecycle(t *testing.T) {
	svc := newTestService()

	cart := svc.CreateCart()
	if cart.ID == "" {
		t.Fatal("cart has no ID")
	}

	cart, err := svc.AddToCart(cart.ID, "p-limewash", "v-limewash-linen", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cart.Items) != 1 || cart.Items[0].Quantity != 2 {
		t.Fatalf("expected 1 line with quantity 2, got %+v", cart.Items)
	}
	if cart.TotalCents != 2*8900 {
		t.Errorf("expected total %d, got %d", 2*8900, cart.TotalCents)
	}

	// Adding the same variant again merges quantities.
	cart, err = svc.AddToCart(cart.ID, "p-limewash", "v-limewash-linen", 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cart.Items[0].Quantity != 3 {
		t.Errorf("expected merged quantity 3, got %d", cart.Items[0].Quantity)
	}

	// A second product adds a line.
	cart, err = svc.AddToCart(cart.ID, "p-vase", "v-vase-terra", 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cart.Items) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(cart.Items))
	}

	// Update quantity, then remove the line.
	cart, err = svc.UpdateCartItem(cart.ID, "v-limewash-linen", 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cart.Items[0].Quantity != 1 {
		t.Errorf("expected quantity 1 after update, got %d", cart.Items[0].Quantity)
	}
	cart, err = svc.RemoveFromCart(cart.ID, "v-vase-terra")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cart.Items) != 1 {
		t.Errorf("expected 1 line after removal, got %d", len(cart.Items))
	}
}

func TestAddToCart_RejectsExcessiveQuantityWithoutMutatingCart(t *testing.T) {
	svc := newTestService()
	cart := svc.CreateCart()
	huge := int(^uint(0) >> 1)

	if _, err := svc.AddToCart(cart.ID, "p-limewash", "v-limewash-linen", huge); !errors.Is(err, ErrInvalidQuantity) {
		t.Fatalf("expected ErrInvalidQuantity, got %v", err)
	}

	after, err := svc.GetCart(cart.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Items) != 0 || after.TotalCents != 0 {
		t.Fatalf("rejected add mutated cart: %+v", after)
	}
}

func TestAddToCart_EnforcesQuantityLimitWhenMerging(t *testing.T) {
	svc := newTestService()
	cart := svc.CreateCart()
	if _, err := svc.AddToCart(cart.ID, "p-limewash", "v-limewash-linen", MaxCartQuantity); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.AddToCart(cart.ID, "p-limewash", "v-limewash-linen", 1); !errors.Is(err, ErrInvalidQuantity) {
		t.Fatalf("expected ErrInvalidQuantity, got %v", err)
	}
	after, err := svc.GetCart(cart.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Items[0].Quantity != MaxCartQuantity || after.TotalCents != int64(MaxCartQuantity)*8900 {
		t.Fatalf("rejected merge changed the line: %+v", after.Items[0])
	}
}

func TestUpdateCartItem_RejectsNegativeAndExcessiveQuantities(t *testing.T) {
	svc := newTestService()
	cart := svc.CreateCart()
	if _, err := svc.AddToCart(cart.ID, "p-limewash", "v-limewash-linen", 1); err != nil {
		t.Fatal(err)
	}

	for _, quantity := range []int{-1, MaxCartQuantity + 1} {
		if _, err := svc.UpdateCartItem(cart.ID, "v-limewash-linen", quantity); !errors.Is(err, ErrInvalidQuantity) {
			t.Fatalf("quantity %d: expected ErrInvalidQuantity, got %v", quantity, err)
		}
	}
	after, err := svc.GetCart(cart.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Items) != 1 || after.Items[0].Quantity != 1 {
		t.Fatalf("invalid updates changed cart: %+v", after)
	}
}

func TestCartArithmeticRejectsOverflow(t *testing.T) {
	if _, err := calculateLineTotal(math.MaxInt64, 2); !errors.Is(err, ErrInvalidCartTotal) {
		t.Fatalf("expected line overflow error, got %v", err)
	}
	items := []CartItem{
		{LineTotalCents: math.MaxInt64},
		{LineTotalCents: 1},
	}
	if err := validateCartTotal(items); !errors.Is(err, ErrInvalidCartTotal) {
		t.Fatalf("expected cart overflow error, got %v", err)
	}
}

func TestAddToCart_UnknownVariantRejected(t *testing.T) {
	svc := newTestService()

	cart := svc.CreateCart()
	if _, err := svc.AddToCart(cart.ID, "p-vase", "v-unknown", 1); err == nil {
		t.Fatal("expected error for unknown variant, got nil")
	}
	// Out of stock variants are rejected too.
	if _, err := svc.AddToCart(cart.ID, "p-chair", "v-chair-black", 1); err == nil {
		t.Fatal("expected error for out-of-stock variant, got nil")
	}
}

func TestCheckout_CreatesOrderAndClearsCart(t *testing.T) {
	svc := newTestService()

	cart := svc.CreateCart()
	cart, err := svc.AddToCart(cart.ID, "p-limewash", "v-limewash-linen", 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	order, err := svc.Checkout(cart.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if order.Status != "placed" {
		t.Errorf("expected status placed, got %s", order.Status)
	}
	if order.TotalCents != 8900 {
		t.Errorf("expected total 8900, got %d", order.TotalCents)
	}

	fetched, err := svc.GetOrder(order.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fetched.ID != order.ID {
		t.Errorf("fetched order %s, expected %s", fetched.ID, order.ID)
	}

	// The cart is empty after checkout.
	after, err := svc.GetCart(cart.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(after.Items) != 0 {
		t.Errorf("expected empty cart after checkout, got %d items", len(after.Items))
	}

	// Checking out an empty cart fails.
	if _, err := svc.Checkout(cart.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound for empty cart, got %v", err)
	}
}
