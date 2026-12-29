package main

import "fmt"

type Symbol int

const (
	CalcSymbol     Symbol = 0
	AppendSymbol   Symbol = 1
	GetIndexSymbol Symbol = 2
)

type Calc struct {
	Mul int
	Inc int
}

type Fancy struct {
	Data          []int
	CalcSeq       []Calc
	ModData       int
	CalcIndex     map[int]int
	CurrentSymbol Symbol
}

func Constructor() Fancy {
	return Fancy{
		Data:          make([]int, 0, 1024),
		ModData:       1e9 + 7,
		CalcSeq:       make([]Calc, 0, 1024),
		CalcIndex:     make(map[int]int),
		CurrentSymbol: -1,
	}
}

func (this *Fancy) Append(val int) {
	this.Data = append(this.Data, val)
	calcSeqLen := len(this.CalcSeq)
	// 标记运算符索引
	this.CalcIndex[len(this.Data)-1] = calcSeqLen

	if this.CurrentSymbol != AppendSymbol && calcSeqLen > 0 {
		this.CalcSeq = append(this.CalcSeq, Calc{
			Mul: 1,
			Inc: 0,
		})
	}
	this.CurrentSymbol = AppendSymbol
}

func (this *Fancy) AddAll(inc int) {
	for i := range this.CalcSeq {
		this.CalcSeq[i].Inc = (this.CalcSeq[i].Inc + inc) % this.ModData
	}

	if len(this.CalcSeq) == 0 || this.CurrentSymbol == GetIndexSymbol {
		this.CalcSeq = append(this.CalcSeq, Calc{
			Mul: 1,
			Inc: inc,
		})
	}
	this.CurrentSymbol = CalcSymbol
}

func (this *Fancy) MultAll(m int) {
	for i := range this.CalcSeq {
		this.CalcSeq[i].Mul = this.CalcSeq[i].Mul * m % this.ModData
		this.CalcSeq[i].Inc = this.CalcSeq[i].Inc * m % this.ModData
	}

	if len(this.CalcSeq) == 0 || this.CurrentSymbol == GetIndexSymbol {
		this.CalcSeq = append(this.CalcSeq, Calc{
			Mul: m,
		})
	}
	this.CurrentSymbol = CalcSymbol
}

func (this *Fancy) GetIndex(idx int) int {
	if idx >= len(this.Data) {
		return -1
	}
	value := this.Data[idx]
	calcInx, ok := this.CalcIndex[idx]
	if ok && len(this.CalcSeq) > calcInx {
		value = (value*this.CalcSeq[calcInx].Mul%this.ModData + this.CalcSeq[calcInx].Inc) % this.ModData
	}

	this.CurrentSymbol = GetIndexSymbol
	return value
}

func main() {
	fancy := Constructor()
	/*
		fancy.Append(2)
		fancy.AddAll(3)
		fancy.Append(7)
		fancy.MultAll(2)
		fmt.Println(fancy.GetIndex(0))
		fancy.AddAll(3)
		fancy.Append(10)
		fancy.MultAll(2)
		fmt.Println(fancy.GetIndex(0))
		fmt.Println(fancy.GetIndex(1))
		fmt.Println(fancy.GetIndex(2))
	*/
	/*
		fancy.Append(8)
		fmt.Println(fancy.GetIndex(0))
		fancy.MultAll(7)
		fancy.Append(5)
		fmt.Println(fancy.GetIndex(0))
		fancy.Append(3)
		fancy.AddAll(6)
		fmt.Println(fancy.GetIndex(0))
	*/

	fancy.Append(3)
	fancy.Append(7)
	fancy.MultAll(4)
	fancy.AddAll(6)
	fancy.Append(7)
	fancy.Append(3)
	fmt.Println(fancy.GetIndex(3)) // 第一次 getIndex
	fancy.MultAll(7)
	fancy.MultAll(5)
	fmt.Println(fancy.GetIndex(2)) // 第二次
	fmt.Println(fancy.GetIndex(3)) // 第三次
	fancy.AddAll(5)
	fancy.Append(8)
	fancy.Append(10)
	fmt.Println(fancy.GetIndex(1)) // 第四次
	fmt.Println(fancy.GetIndex(4)) // 第五次
}
