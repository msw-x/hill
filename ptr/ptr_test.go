package ptr

import (
	"testing"
)

func TestOf(t *testing.T) {
	// Test for int
	intVal := 42
	intPtr := Of(intVal)
	if intPtr == nil {
		t.Error("Of(42) returned nil")
	}
	if *intPtr != intVal {
		t.Errorf("Of(42) = %v, expected %v", *intPtr, intVal)
	}

	// Test for string
	strVal := "test"
	strPtr := Of(strVal)
	if strPtr == nil {
		t.Error("Of(\"test\") returned nil")
	}
	if *strPtr != strVal {
		t.Errorf("Of(\"test\") = %v, expected %v", *strPtr, strVal)
	}

	// Test for struct
	type Person struct {
		Name string
		Age  int
	}
	person := Person{Name: "Alice", Age: 30}
	personPtr := Of(person)
	if personPtr == nil {
		t.Error("Of(struct) returned nil")
	}
	if personPtr.Name != person.Name || personPtr.Age != person.Age {
		t.Errorf("Of(struct) = %v, expected %v", *personPtr, person)
	}
}

func TestTo(t *testing.T) {
	// Test with non-nil pointer
	intVal := 100
	intPtr := &intVal
	result := To(intPtr)
	if result != intVal {
		t.Errorf("To(&100) = %v, expected %v", result, intVal)
	}

	// Test with nil pointer (should return zero value)
	var nilPtr *int
	result = To(nilPtr)
	var zeroInt int
	if result != zeroInt {
		t.Errorf("To(nil) = %v, expected %v (zero value)", result, zeroInt)
	}

	// Test for string
	strVal := "hello"
	strPtr := &strVal
	strResult := To(strPtr)
	if strResult != strVal {
		t.Errorf("To(&\"hello\") = %v, expected %v", strResult, strVal)
	}
}

func TestToDef(t *testing.T) {
	// Test with non-nil pointer
	defaultVal := 0
	intVal := 42
	intPtr := &intVal
	result := ToDef(intPtr, defaultVal)
	if result != intVal {
		t.Errorf("ToDef(&42, 0) = %v, expected %v", result, intVal)
	}

	// Test with nil pointer (should return default value)
	var nilPtr *int
	defaultVal = 999
	result = ToDef(nilPtr, defaultVal)
	if result != defaultVal {
		t.Errorf("ToDef(nil, 999) = %v, expected %v", result, defaultVal)
	}

	// Test for string
	strDefault := "default"
	strVal := "actual"
	strPtr := &strVal
	strResult := ToDef(strPtr, strDefault)
	if strResult != strVal {
		t.Errorf("ToDef(&\"actual\", \"default\") = %v, expected %v", strResult, strVal)
	}

	// Test for string with nil pointer
	var nilStrPtr *string
	strResult = ToDef(nilStrPtr, strDefault)
	if strResult != strDefault {
		t.Errorf("ToDef(nil, \"default\") = %v, expected %v", strResult, strDefault)
	}
}

func TestNilIfDef(t *testing.T) {
	// Test with zero value (should return nil)
	var zeroInt int
	result := NilIfDef(zeroInt)
	if result != nil {
		t.Errorf("NilIfDef(0) = %v, expected nil", result)
	}

	// Test with non-zero value (should return pointer)
	intVal := 42
	result = NilIfDef(intVal)
	if result == nil {
		t.Error("NilIfDef(42) returned nil")
	} else if *result != intVal {
		t.Errorf("NilIfDef(42) = %v, expected %v", *result, intVal)
	}

	// Test for string with empty string
	emptyStr := ""
	strResult := NilIfDef(emptyStr)
	if strResult != nil {
		t.Errorf("NilIfDef(\"\") = %v, expected nil", strResult)
	}

	// Test for string with non-empty string
	strVal := "test"
	strResult = NilIfDef(strVal)
	if strResult == nil {
		t.Error("NilIfDef(\"test\") returned nil")
	} else if *strResult != strVal {
		t.Errorf("NilIfDef(\"test\") = %v, expected %v", *strResult, strVal)
	}

	// Test for custom type
	type MyInt int
	var zeroMyInt MyInt
	myResult := NilIfDef(zeroMyInt)
	if myResult != nil {
		t.Errorf("NilIfDef(MyInt(0)) = %v, expected nil", myResult)
	}

	myVal := MyInt(10)
	myResult = NilIfDef(myVal)
	if myResult == nil {
		t.Error("NilIfDef(MyInt(10)) returned nil")
	} else if *myResult != myVal {
		t.Errorf("NilIfDef(MyInt(10)) = %v, expected %v", *myResult, myVal)
	}
}

func TestEqual(t *testing.T) {
	// Test: both nil
	if !Equal[int](nil, nil) {
		t.Error("Equal(nil, nil) = false, expected true")
	}

	// Test: one nil, the other not nil
	val1 := 42
	ptr1 := &val1
	if Equal(ptr1, nil) {
		t.Error("Equal(&42, nil) = true, expected false")
	}
	if Equal[int](nil, ptr1) {
		t.Error("Equal(nil, &42) = true, expected false")
	}

	// Test: both not nil, same values
	val2 := 42
	ptr2 := &val2
	if !Equal(ptr1, ptr2) {
		t.Error("Equal(&42, &42) = false, expected true")
	}

	// Test: both not nil, different values
	val3 := 100
	ptr3 := &val3
	if Equal(ptr1, ptr3) {
		t.Error("Equal(&42, &100) = true, expected false")
	}

	// Test for string
	str1 := "test"
	strPtr1 := &str1
	strPtr2 := &str1
	if !Equal(strPtr1, strPtr2) {
		t.Error("Equal(&\"test\", &\"test\") = false, expected true")
	}

	str2 := "other"
	strPtr3 := &str2
	if Equal(strPtr1, strPtr3) {
		t.Error("Equal(&\"test\", &\"other\") = true, expected false")
	}
}

func TestClone(t *testing.T) {
	// Test with non-nil pointer
	intVal := 42
	ptr := &intVal
	clone := Clone(ptr)

	if clone == nil {
		t.Error("Clone(&42) returned nil")
	}
	if clone == ptr {
		t.Error("Clone returned the same pointer, expected a new copy")
	}
	if *clone != *ptr {
		t.Errorf("Clone(&42) = %v, expected %v", *clone, *ptr)
	}

	// Test with nil pointer
	var nilPtr *int
	nilClone := Clone(nilPtr)
	if nilClone != nil {
		t.Errorf("Clone(nil) = %v, expected nil", nilClone)
	}

	// Test for string
	strVal := "test"
	strPtr := &strVal
	strClone := Clone(strPtr)
	if strClone == nil {
		t.Error("Clone(&\"test\") returned nil")
	}
	if strClone == strPtr {
		t.Error("Clone returned the same pointer for string, expected a new copy")
	}
	if *strClone != *strPtr {
		t.Errorf("Clone(&\"test\") = %v, expected %v", *strClone, *strPtr)
	}

	// Test for struct
	type Point struct {
		X, Y int
	}
	point := Point{X: 1, Y: 2}
	pointPtr := &point
	pointClone := Clone(pointPtr)
	if pointClone == nil {
		t.Error("Clone(&struct) returned nil")
	}
	if pointClone == pointPtr {
		t.Error("Clone returned the same pointer for struct, expected a new copy")
	}
	if pointClone.X != pointPtr.X || pointClone.Y != pointPtr.Y {
		t.Errorf("Clone(&struct) = %v, expected %v", *pointClone, *pointPtr)
	}
}
