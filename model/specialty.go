package model

import "encoding/xml"

type ResultListSpecialty struct {
    XMLName     xml.Name    `xml:"Result" json:"-"`
    Specialties []Specialty `xml:"Specialty"`
    Success     Success     `xml:"Success"`
    Error       Error       `xml:"Error"`
}

type Specialty struct {
    XMLName     xml.Name `xml:"Specialty" json:"-"`
    Code        string   `xml:"Code" json:"code"`
    Description string   `xml:"Description" json:"description"`
}