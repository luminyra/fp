package fp_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/luminyra/fp"
)

func ExampleOptionOf() {
	coupons := map[string]string{"alice": " SHIPFREE ", "bob": " "}
	for _, customer := range []string{"alice", "bob", "carol"} {
		code, ok := coupons[customer]
		coupon := fp.OptionOf(strings.TrimSpace(code), ok).Filter(func(s string) bool { return s != "" })
		fmt.Println(customer, coupon.Or("no coupon"))
	}
	// Output:
	// alice SHIPFREE
	// bob no coupon
	// carol no coupon
}

func ExampleOption_AndThen() {
	parseQuantity := func(s string) fp.Option[int] {
		n, err := strconv.Atoi(s)
		return fp.OptionOf(n, err == nil && n > 0)
	}
	unitCents := 1500
	for _, quantity := range []fp.Option[string]{fp.Some("3"), fp.Some("0"), fp.None[string]()} {
		lineCents := quantity.AndThen(parseQuantity).Map(func(n int) int { return n * unitCents })
		fmt.Println(lineCents)
	}
	// Output:
	// Some(4500)
	// None
	// None
}

func ExampleOption_All() {
	coupons := []fp.Option[string]{fp.None[string](), fp.Some("SHIPFREE")}
	for _, coupon := range coupons {
		for code := range coupon.All() {
			fmt.Println("apply", code)
		}
	}
	// Output: apply SHIPFREE
}

func ExampleOption_json() {
	type Order struct {
		ID     int               `json:"id"`
		Coupon fp.Option[string] `json:"coupon"`
	}
	encoded, err := json.Marshal([]Order{{ID: 42, Coupon: fp.Some("SHIPFREE")}, {ID: 43}})
	if err != nil {
		panic(err)
	}
	fmt.Println(string(encoded))

	for _, raw := range []string{`{"id":44}`, `{"id":45,"coupon":null}`} {
		var order Order
		if err := json.Unmarshal([]byte(raw), &order); err != nil {
			panic(err)
		}
		fmt.Println(order.ID, order.Coupon.IsNone())
	}
	// Output:
	// [{"id":42,"coupon":"SHIPFREE"},{"id":43,"coupon":null}]
	// 44 true
	// 45 true
}

func ExampleResult_AndThen() {
	type address struct {
		Street string
		City   string
	}
	decode := func(raw string) (address, error) {
		var dest address
		err := json.Unmarshal([]byte(raw), &dest)
		return dest, err
	}
	mailingLabel := func(dest address) (string, error) {
		if dest.Street == "" || dest.City == "" {
			return "", errors.New("street and city are required")
		}
		return dest.Street + ", " + dest.City, nil
	}
	for _, raw := range []string{`{"street":"12 Oak St","city":"Portland"}`, `{"city":"Portland"}`, `{`} {
		fmt.Println(fp.ResultOf(decode(raw)).AndThen(mailingLabel))
	}
	// Output:
	// Ok(12 Oak St, Portland)
	// Err(street and city are required)
	// Err(unexpected end of JSON input)
}

func ExampleResult_addressFailure() {
	address := fp.Errf[string]("no shipping address on order")
	_, err := address.MapErr(func(err error) error { return fmt.Errorf("order 42: %w", err) }).Get()
	fmt.Println(err)

	saved := map[string]string{"alice": "12 Oak St, Portland"}
	destination := address.Recover(func(error) (string, error) {
		if addr, ok := saved["alice"]; ok {
			return addr, nil
		}
		return "", errors.New("no saved customer address")
	})
	fmt.Println(destination)
	// Output:
	// order 42: no shipping address on order
	// Ok(12 Oak St, Portland)
}

func ExampleResult_Map() {
	type address struct{ street, city string }
	destination := fp.Ok(address{"12 Oak St", "Portland"})
	label, err := destination.Map(func(a address) string { return a.street + ", " + a.city }).Get()
	fmt.Println(label, err)
	// Output: 12 Oak St, Portland <nil>
}

func ExampleEither_Fold() {
	productRef := func(raw string) fp.Either[string, int] {
		if id, err := strconv.Atoi(raw); err == nil {
			return fp.Right[string](id)
		}
		return fp.Left[string, int](raw)
	}
	for _, raw := range []string{"42", "SKU-101"} {
		name := productRef(raw).Fold(
			func(sku string) string { return "SKU: " + sku },
			func(id int) string { return fmt.Sprintf("product ID: %d", id) },
		)
		fmt.Println(name)
	}
	// Output:
	// product ID: 42
	// SKU: SKU-101
}

func ExampleEither_productReferences() {
	refs := []fp.Either[string, int]{fp.Right[string](42), fp.Left[string, int]("SKU-101")}
	for _, ref := range refs {
		productPath := ref.MapRight(func(id int) string { return fmt.Sprintf("/products/%d", id) })
		fmt.Println(productPath.Right(), ref.Swap())
	}
	// Output:
	// Some(/products/42) Left(42)
	// None Right(SKU-101)
}
