package builtinmethods

type Mapstructure struct{}

func (m Mapstructure) String() string {
	panic("not implemented")
}

func (m *Mapstructure) UnmarshalMapstructure(input any) error {
	panic("not implemented")
}
