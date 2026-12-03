package disablebuiltin

type Mapstructure struct{} // want `the methods of "Mapstructure" use pointer receiver and non-pointer receiver.`

func (m Mapstructure) String() string {
	panic("not implemented")
}

func (m *Mapstructure) UnmarshalMapstructure(input any) error {
	panic("not implemented")
}
