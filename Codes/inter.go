package main

type shape interface{
	Area() float64
	Perimeter() float64
}

type rectangle struct{}

func (r rectangle) Area() float64{
	return 3.8989
}

func (r rectangle) Perimeter() float64{
	return 3.8989
}

type triangle struct{}

func (t triangle) Area() float64{
	return 45.432
}
func (t triangle) Perimeter() float64{
	return 45.432
}

type something struct{
	shape
}

func main(){

}