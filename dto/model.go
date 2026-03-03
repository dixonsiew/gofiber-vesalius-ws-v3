package dto

type PostCreateNewPatientData struct {
    DocNo           string `json:"docNo"`
    Name            string `json:"name"`
    DOB             string `json:"dob"`
    Sex             string `json:"sex"`
    Contact         string `json:"contact"`
    Address1        string `json:"address1"`
    Address2        string `json:"address2"`
    Address3        string `json:"address3"`
    PostCode        string `json:"postCode"`
    CityState       string `json:"cityState"`
    WorkstationCode string `json:"workstationCode"`
}

type PostNextAvailableSlotsDto struct {
    SpecialtyCode string `json:"specialtyCode"`
    MCR           string `json:"mcr"`
    StartDate     string `json:"startDate"`
    StartTime     string `json:"startTime"`
    CaseType      string `json:"caseType"`
}

type PostMakeAppointmentDto struct {
    SlotNumber string `json:"slotNumber"`
    CaseType   string `json:"caseType"`
}

type PostChangeAppointmentDto struct {
    SlotNumber        string `json:"slotNumber"`
    AppointmentNumber string `json:"appointmentNumber"`
    Reason            string `json:"reason"`
}

type PostCancelAppointmentDto struct {
    AppointmentNumber string `json:"appointmentNumber"`
    Reason            string `json:"reason"`
}

type PostProcessDoctorToDoAcknowledgeDto struct {
    NotificationType string `json:"notificationType"`
    AccessionNo      string `json:"accessionNo"`
    Remark           string `json:"remark"`
}

type PostProcessDoctorReviewInvestigationDto struct {
    PRN          string `json:"prn"`
    AccessionNo  string `json:"accessionNo"`
    ReviewDoctor string `json:"reviewDoctor"`
    ReviewDate   string `json:"reviewDate"`
    ReviewTime   string `json:"reviewTime"`
}