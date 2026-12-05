package main

import "fmt"

func main() {

	// quando as regiões são totalmente iguais
	rg1 := fakeRegions("RG")
	rg2 := fakeRegions("RG")
	if rg1.Equals(rg2) {
		fmt.Println("Region", rg1.Name, "is equal to", rg2.Name)
	} else {
		fmt.Println("Region", rg1.Name, "is different to", rg2.Name)
	}

	// quando as regiões são totalmente diferentes
	rg1 = fakeRegions("RJ")
	rg2 = fakeRegions("SP")
	if rg1.Equals(rg2) {
		fmt.Println("Region", rg1.Name, "is equal to", rg2.Name)
	} else {
		fmt.Println("Region", rg1.Name, "is different to", rg2.Name)
	}

	// quando um região tem mais subregiões que a outra
	rg1 = fakeRegions("RG")
	rg2 = fakeRegions("RG")
	rg2.Add(New("Aditional", "Aditional subregion"))
	if rg1.Equals(rg2) {
		fmt.Println("Region", rg1.Name, "is equal to", rg2.Name)
	} else {
		fmt.Println("Region", rg1.Name, "is different to", rg2.Name)
	}

	// quando as regiões tem a mesma quantidade de subregiões mas possui uma subregião diferente
	rg1 = fakeRegions("RG")
	rg2 = fakeRegions("RG")
	if sr, ok := rg2.Retrieve("RG_SR1"); ok {
		nr := fakeRegions("RG_SR1_NR")
		sr.Add(nr)
		rg2.Add(sr)
	}
	if rg1.Equals(rg2) {
		fmt.Println("Region", rg1.Name, "is equal to", rg2.Name)
	} else {
		fmt.Println("Region", rg1.Name, "is different to", rg2.Name)
	}

}

type Region struct {
	Label   string
	Name    string
	Regions map[string]Region
}

func New(l, n string) Region {
	return Region{
		Label:   l,
		Name:    n,
		Regions: make(map[string]Region),
	}
}

func (r Region) Add(n Region) {
	r.Regions[n.Label] = n
}

func (r Region) Retrieve(l string) (Region, bool) {
	if sr, ok := r.Regions[l]; ok {
		return sr, ok
	}
	return Region{}, false
}

func (r Region) Equals(o Region) bool {
	if r.Label != o.Label {
		return false
	}
	if len(r.Regions) != len(o.Regions) {
		return false
	}
	for _, ch := range o.Regions {
		if sr, ok := r.Regions[ch.Label]; ok {
			if !sr.Equals(ch) {
				return false
			}
		} else {
			return false
		}
	}
	return true
}

func fakeRegions(k string) Region {
	r := New(k, fmt.Sprintf("Region %s", k))
	for i := 1; i <= 10; i++ {
		sr := New(fmt.Sprintf("%s_SR%d", k, i), fmt.Sprintf("SubRegion %d", i))
		r.Add(sr)
	}

	return r
}
