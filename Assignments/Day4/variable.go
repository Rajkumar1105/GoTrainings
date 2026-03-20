package main

import (
	"fmt"
	"math"
	"unsafe"
)

func main() {

	/*
		1. Declare variables of types int8, int16, int32, int64, uint8, uint16, uint32, and uint64. Assign them their maximum values and print.

		2. Demonstrate integer overflow by assigning uint8 variable with 255 then adding 1. Print before and after values.

		3. Show precision differences between float32 and float64 by computing 1.0/3.0 with both types and printing with 10 decimal places.

		4. Create two bool variables and print.

		5. Write two functions - one returning a value, one returning a pointer to local variable. Build with -gcflags="-m" to analyze escape.

		6. Use unsafe.Sizeof() to print sizes of all integer types, float types, bool, and string.

		7. Create exported and unexported variables in a separate package. Try accessing both from main package and handle the error.

		8. Declare x := 10 in main. Inside a block, redeclare x := 20. Print both values to demonstrate shadowing.

		9. Use _ to ignore multiple return values from a function. Try to declare _ as a variable and assign to it.

		10. Create package-level variables using grouped declaration at global scope. Initialize some, leave others with zero values.

		11. Declare variable inside for loop: for i := 0; i < 3; i++ { x := i*2 }. Try to access x outside loop and handle error.

		12. Compare performance concept: Create slice with pre-allocated capacity vs dynamic appends (just write both versions).

		13. Create large array [1000000]int locally in function. Check if it escapes with -gcflags="-m".

		14. Declare variables without initialization: var a int; var b float64; var c string; var d bool; var e *int; var f []int; var g map[string]int. Print them to show zero values.

		15. Declare multiple variables in single line: var a, b, c int = 1, 2, 3. Then update them in single assignment: a, b, c = 4, 5, 6.

		16. Swap two variables without temporary: x, y := 10, 20; x, y = y, x. Print before and after.

		17. Try redeclaring variables with := when no new variables: x, y := 10, 20; x, y := 30, 40. Handle error.

		18. Redeclare with one new variable: x, z := 50, 60. Print both.

		19. Use math.MaxInt32, math.MinInt32, math.MaxUint32 constants. Assign them to variables and print.

		20. Declare variables with zero values and check if they equal nil for pointer, slice, and map types.


	*/
	var (
		a int8   = 127
		b int16  = 32767
		c int32  = 2147483647
		d int64  = 9223372036854775807
		e uint8  = 255
		f uint16 = 65535
		g uint32 = 4294967295
		h uint64 = 18446744073709551615
	)
	fmt.Println("signed intgegers : ", a, b, c, d)
	fmt.Println("Unsigned Integeres : ", e, f, g, h)

	var i uint8 = 255
	fmt.Println("before overflowing", i)
	// i = 256
	// fmt.Println("After Overflowing",i)

	f32 := float32(1.0 / 3.0)
	f64 := float64(1.0 / 3.0)

	fmt.Printf("float32: %.10f\n", f32)
	fmt.Printf("float64: %.10f\n", f64)

	var tr bool = true
	var fl bool = false
	fmt.Println(tr, fl)

	const str string = "CEO"

	fmt.Println("int8:", unsafe.Sizeof(a))
	fmt.Println("int16:", unsafe.Sizeof(b))
	fmt.Println("int32:", unsafe.Sizeof(c))
	fmt.Println("int64:", unsafe.Sizeof(d))
	fmt.Println("uint8:", unsafe.Sizeof(e))
	fmt.Println("float32:", unsafe.Sizeof(f32))
	fmt.Println("float64:", unsafe.Sizeof(f64))
	fmt.Println("bool:", unsafe.Sizeof(tr))
	fmt.Println("string:", unsafe.Sizeof(str))

	x := 10
	{
		x := 20
		fmt.Println("inside block : ", x)
	}
	fmt.Println("outside block : ", x)

	val, _ := twoReturns()
	fmt.Println("Used value:", val)

	for i := 0; i < 3; i++ {
		x := i * 2
		fmt.Println("Inside loop x:", x)
	}

	var s1 []int
	for i := 0; i < 10; i++ {
		s1 = append(s1, i)
	}

	s2 := make([]int, 0, 10)
	for i := 0; i < 10; i++ {
		s2 = append(s2, i)
	}

	var (
		a1 int
		b1 float64
		c1 string
		d1 bool
		e1 *int
		f1 []int
		g1 map[string]int
	)

	fmt.Println("Zero values:", a1, b1, c1, d1, e1, f1, g1)

	var m, n, o int = 1, 2, 3
	m, n, o = 4, 5, 6
	fmt.Println(m, n, o)

	p, q := 10, 20
	p, q = q, p
	fmt.Println("Swapped:", p, q)

	p, z := 50, 60
	fmt.Println(p, z)

	max32 := math.MaxInt32
	min32 := math.MinInt32
	maxU32 := math.MaxUint32

	fmt.Println(max32, min32, maxU32)

	fmt.Println("pointer nil:", e1 == nil)
	fmt.Println("slice nil:", f1 == nil)
	fmt.Println("map nil:", g1 == nil)

}

var (
	pkgInt    int
	pkgFloat  float64 = 3.14
	pkgString string
	pkgBool   bool
)

func returnValue() int {
	x := 10
	return x
}

func returnPointer() *int {
	x := 20
	return &x
}

func largeArray() {
	var arr [1_000_000]int
	_ = arr
}

func twoReturns() (int, int) {
	return 10, 20
}
