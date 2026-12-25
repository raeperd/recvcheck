package methodnames

type AtCap struct{} // want `^the methods of "AtCap" use pointer receiver and non-pointer receiver. Value receiver on C, A, B$`

func (*AtCap) X() {}
func (*AtCap) Y() {}
func (*AtCap) Z() {}
func (AtCap) C()  {}
func (AtCap) A()  {}
func (AtCap) B()  {}

type OverCap struct{} // want `^the methods of "OverCap" use pointer receiver and non-pointer receiver. Value receiver on E, D, C and 2 more$`

func (*OverCap) V() {}
func (*OverCap) W() {}
func (*OverCap) X() {}
func (*OverCap) Y() {}
func (*OverCap) Z() {}
func (OverCap) E()  {}
func (OverCap) D()  {}
func (OverCap) C()  {}
func (OverCap) B()  {}
func (OverCap) A()  {}

type OtherFile struct{} // want `^the methods of "OtherFile" use pointer receiver and non-pointer receiver. Value receiver on Get, Len$`

func (*OtherFile) Set() {}
func (OtherFile) Get()  {}
