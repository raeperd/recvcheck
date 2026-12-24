package methodnames

type ValueMinority struct{} // want `^the methods of "ValueMinority" use pointer receiver and non-pointer receiver. Value receiver on Get$`

func (*ValueMinority) Set()   {}
func (*ValueMinority) Reset() {}
func (ValueMinority) Get()    {}

type PointerMinority struct{} // want `^the methods of "PointerMinority" use pointer receiver and non-pointer receiver. Pointer receiver on Set$`

func (*PointerMinority) Set()  {}
func (PointerMinority) Get()   {}
func (PointerMinority) Close() {}

// Tie names the value side, the one the suggested fix changes.
type Tie struct{} // want `^the methods of "Tie" use pointer receiver and non-pointer receiver. Value receiver on Get$`

func (*Tie) Set() {}
func (Tie) Get()  {}

// ExcludedMethod leaves UnmarshalJSON out of both the count and the names.
type ExcludedMethod struct{} // want `^the methods of "ExcludedMethod" use pointer receiver and non-pointer receiver. Pointer receiver on Set$`

func (*ExcludedMethod) UnmarshalJSON([]byte) error { return nil }
func (*ExcludedMethod) Set()                       {}
func (ExcludedMethod) Get()                        {}
func (ExcludedMethod) Close()                      {}
