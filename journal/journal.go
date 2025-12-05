package journal

type Journal struct {
	DatDir   string
	Datafile string
	Entries  []Entry
}
