package dto

type ItemsResponse struct {
	Items []ItemsXML `xml:"item"`
}

type ItemsXML struct {
	Id       int    `xml:"id"`
	Name     string `xml:"name"`
	Currator int    `xml:"currator"`
}
