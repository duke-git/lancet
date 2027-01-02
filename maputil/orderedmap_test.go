package maputil

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/duke-git/lancet/v2/internal"
)

func TestOrderedMap_Set_Get(t *testing.T) {
	om := NewOrderedMap[string, int]()

	om.Set("a", 1)
	om.Set("b", 2)
	om.Set("c", 3)

	assert := internal.NewAssert(t, "TestOrderedMap_Set_Get")

	val, ok := om.Get("a")
	assert.Equal(1, val)
	assert.Equal(true, ok)

	om.Set("a", 2)
	val, _ = om.Get("a")
	assert.Equal(2, val)

	val, ok = om.Get("d")
	assert.Equal(false, ok)
	assert.Equal(0, val)
}

func TestOrderedMap_Front_Back(t *testing.T) {
	om := NewOrderedMap[string, int]()

	om.Set("a", 1)
	om.Set("b", 2)
	om.Set("c", 3)

	assert := internal.NewAssert(t, "TestOrderedMap_Front_Back")

	frontElement, ok := om.Front()
	assert.Equal("a", frontElement.Key)
	assert.Equal(1, frontElement.Value)
	assert.Equal(true, ok)

	backElement, ok := om.Back()
	assert.Equal("c", backElement.Key)
	assert.Equal(3, backElement.Value)
	assert.Equal(true, ok)
}

func TestOrderedMap_Delete_Clear(t *testing.T) {
	om := NewOrderedMap[string, int]()

	om.Set("a", 1)
	om.Set("b", 2)
	om.Set("c", 3)

	assert := internal.NewAssert(t, "TestOrderedMap_Delete_Clear")

	assert.Equal(3, om.Len())

	om.Delete("b")
	assert.Equal(2, om.Len())

	om.Clear()
	assert.Equal(0, om.Len())
}

func TestOrderedMap_Keys_Values(t *testing.T) {
	om := NewOrderedMap[string, int]()

	om.Set("a", 1)
	om.Set("b", 2)
	om.Set("c", 3)

	assert := internal.NewAssert(t, "TestOrderedMap_Keys_Values")

	assert.Equal([]string{"a", "b", "c"}, om.Keys())
	assert.Equal([]int{1, 2, 3}, om.Values())
}

func TestOrderedMap_Contains(t *testing.T) {
	om := NewOrderedMap[string, int]()

	om.Set("a", 1)
	om.Set("b", 2)
	om.Set("c", 3)

	assert := internal.NewAssert(t, "TestOrderedMap_Contains")

	assert.Equal(true, om.Contains("a"))
	assert.Equal(false, om.Contains("d"))
}

func TestOrderedMap_Eelements(t *testing.T) {
	om := NewOrderedMap[string, int]()

	om.Set("a", 1)
	om.Set("b", 2)
	om.Set("c", 3)

	assert := internal.NewAssert(t, "TestOrderedMap_Eelements")

	elements := []struct {
		Key   string
		Value int
	}{
		{"a", 1},
		{"b", 2},
		{"c", 3},
	}

	assert.Equal(elements, om.Elements())
}

func TestOrderedMap_Range(t *testing.T) {
	om := NewOrderedMap[string, int]()

	om.Set("a", 1)
	om.Set("b", 2)
	om.Set("c", 3)
	om.Set("d", 4)

	assert := internal.NewAssert(t, "TestOrderedMap_Range")

	var keys []string
	om.Range(func(key string, value int) bool {
		keys = append(keys, key)
		return key != "c"
	})

	assert.Equal([]string{"a", "b", "c"}, keys)
}

func TestOrderedMap_Iter(t *testing.T) {
	om := NewOrderedMap[string, int]()

	om.Set("a", 1)
	om.Set("b", 2)
	om.Set("c", 3)

	assert := internal.NewAssert(t, "TestOrderedMap_Iter")

	var items []struct {
		Key   string
		Value int
	}

	iterCh := om.Iter()

	for item := range iterCh {
		items = append(items, item)
	}

	expected := []struct {
		Key   string
		Value int
	}{
		{"a", 1},
		{"b", 2},
		{"c", 3},
	}

	assert.Equal(expected, items)
}

func TestOrderedMap_ReverseIter(t *testing.T) {
	om := NewOrderedMap[string, int]()

	om.Set("a", 1)
	om.Set("b", 2)
	om.Set("c", 3)

	assert := internal.NewAssert(t, "TestOrderedMap_ReverseIter")

	var items []struct {
		Key   string
		Value int
	}

	iterCh := om.ReverseIter()

	for item := range iterCh {
		items = append(items, item)
	}

	expected := []struct {
		Key   string
		Value int
	}{
		{"c", 3},
		{"b", 2},
		{"a", 1},
	}

	assert.Equal(expected, items)
}

func TestOrderedMap_IterDoesNotHoldLock(t *testing.T) {
	assert := internal.NewAssert(t, "TestOrderedMap_IterDoesNotHoldLock")

	type item = struct {
		Key   string
		Value int
	}

	iters := []func(om *OrderedMap[string, int]) <-chan item{
		(*OrderedMap[string, int]).Iter,
		(*OrderedMap[string, int]).ReverseIter,
	}

	for _, iter := range iters {
		om := NewOrderedMap[string, int]()
		om.Set("a", 1)
		om.Set("b", 2)
		om.Set("c", 3)

		done := make(chan struct{})
		go func() {
			defer close(done)

			// stop early, then write
			for range iter(om) {
				break
			}
			om.Set("d", 4)

			// write while iterating
			for item := range iter(om) {
				if item.Value%2 == 0 {
					om.Delete(item.Key)
				}
			}
		}()

		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("the map is still locked by the iterator")
		}

		assert.Equal([]string{"a", "c"}, om.Keys())
	}
}

func TestOrderedMap_SortByKey(t *testing.T) {
	assert := internal.NewAssert(t, "TestOrderedMap_SortByKey")

	om := NewOrderedMap[string, int]()

	om.Set("d", 4)
	om.Set("b", 2)
	om.Set("c", 3)
	om.Set("a", 1)

	om.SortByKey(func(a, b string) bool {
		return a < b
	})

	assert.Equal([]string{"a", "b", "c", "d"}, om.Keys())
}

func TestOrderedMap_MarshalJSON(t *testing.T) {
	om := NewOrderedMap[string, int]()

	om.Set("a", 1)
	om.Set("b", 2)
	om.Set("c", 3)

	assert := internal.NewAssert(t, "TestOrderedMap_MarshalJSON")

	jsonBytes, err := om.MarshalJSON()

	if err != nil {
		t.Errorf("MarshalJSON error: %v", err)
	}

	assert.Equal(`{"a":1,"b":2,"c":3}`, string(jsonBytes))
}

func TestOrderedMap_UnmarshalJSON(t *testing.T) {
	assert := internal.NewAssert(t, "TestOrderedMap_UnmarshalJSON")

	jsonStr := `{"a":1,"b":2,"c":3}`

	om := NewOrderedMap[string, int]()
	err := om.UnmarshalJSON([]byte(jsonStr))
	if err != nil {
		t.Errorf("MarshalJSON error: %v", err)
	}

	assert.Equal(3, om.Len())
	assert.Equal(true, om.Contains("a"))
	assert.Equal(true, om.Contains("b"))
	assert.Equal(true, om.Contains("c"))
}

func TestOrderedMap_MarshalJSON_KeyOrder(t *testing.T) {
	assert := internal.NewAssert(t, "TestOrderedMap_MarshalJSON_KeyOrder")

	om := NewOrderedMap[string, int]()
	om.Set("b", 2)
	om.Set("c", 3)
	om.Set("a", 1)

	jsonBytes, err := om.MarshalJSON()
	assert.IsNil(err)
	assert.Equal(`{"b":2,"c":3,"a":1}`, string(jsonBytes))
}

func TestOrderedMap_UnmarshalJSON_KeyOrder(t *testing.T) {
	assert := internal.NewAssert(t, "TestOrderedMap_UnmarshalJSON_KeyOrder")

	jsonStr := `{"j":10,"i":9,"h":8,"g":7,"f":6,"e":5,"d":4,"c":3,"b":2,"a":1}`

	om := NewOrderedMap[string, int]()
	err := om.UnmarshalJSON([]byte(jsonStr))
	assert.IsNil(err)
	assert.Equal([]string{"j", "i", "h", "g", "f", "e", "d", "c", "b", "a"}, om.Keys())
	assert.Equal([]int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}, om.Values())

	jsonBytes, err := om.MarshalJSON()
	assert.IsNil(err)
	assert.Equal(jsonStr, string(jsonBytes))
}

func TestOrderedMap_UnmarshalJSON_ZeroValue(t *testing.T) {
	assert := internal.NewAssert(t, "TestOrderedMap_UnmarshalJSON_ZeroValue")

	var om OrderedMap[string, int]
	err := om.UnmarshalJSON([]byte(`{"b":2,"a":1}`))
	assert.IsNil(err)
	assert.Equal([]string{"b", "a"}, om.Keys())
	assert.Equal([]int{2, 1}, om.Values())
}

func TestOrderedMap_UnmarshalJSON_StructField(t *testing.T) {
	assert := internal.NewAssert(t, "TestOrderedMap_UnmarshalJSON_StructField")

	var order struct {
		Items OrderedMap[string, int] `json:"items"`
	}
	err := json.Unmarshal([]byte(`{"items":{"coffee":2,"tea":3}}`), &order)
	assert.IsNil(err)
	assert.Equal([]string{"coffee", "tea"}, order.Items.Keys())
	assert.Equal([]int{2, 3}, order.Items.Values())
}

func TestOrderedMap_UnmarshalJSON_EmptyObject(t *testing.T) {
	assert := internal.NewAssert(t, "TestOrderedMap_UnmarshalJSON_EmptyObject")

	var om OrderedMap[string, int]
	err := om.UnmarshalJSON([]byte(`{}`))
	assert.IsNil(err)
	assert.Equal(0, om.Len())

	om.Set("a", 1)
	assert.Equal([]string{"a"}, om.Keys())
}

func TestOrderedMap_UnmarshalJSON_ReplaceContents(t *testing.T) {
	assert := internal.NewAssert(t, "TestOrderedMap_UnmarshalJSON_ReplaceContents")

	om := NewOrderedMap[string, int]()
	om.Set("a", 1)
	om.Set("b", 2)

	err := om.UnmarshalJSON([]byte(`{"c":3,"b":4}`))
	assert.IsNil(err)
	assert.Equal(false, om.Contains("a"))
	assert.Equal([]string{"c", "b"}, om.Keys())
	assert.Equal([]int{3, 4}, om.Values())
}

func TestOrderedMap_UnmarshalJSON_KeyRange(t *testing.T) {
	type id uint8
	var ids OrderedMap[id, string]
	if err := json.Unmarshal([]byte(`{"0":"first","255":"last"}`), &ids); err != nil {
		t.Fatal(err)
	}
	assert := internal.NewAssert(t, "TestOrderedMap_UnmarshalJSON_KeyRange")
	assert.Equal([]id{0, 255}, ids.Keys())
	assert.Equal([]string{"first", "last"}, ids.Values())

	if err := json.Unmarshal([]byte(`{"0":"first","256":"overflow"}`), &ids); err == nil {
		t.Error("expected an error instead of wrapping 256 to key 0")
	}

	var signed OrderedMap[int8, int]
	if err := json.Unmarshal([]byte(`{"-129":1}`), &signed); err == nil {
		t.Error("expected an error for a key below the int8 minimum")
	}

	var floats OrderedMap[float32, int]
	if err := json.Unmarshal([]byte(`{"1e39":1}`), &floats); err == nil {
		t.Error("expected an error for a key outside the float32 range")
	}
}
