package vesalius

import (
    "fmt"
    "slices"
    "strings"
    "vesaliusws/config"
    "vesaliusws/dto"
    "vesaliusws/model"
    "vesaliusws/utils"
    "vesaliusws/ws"

    "github.com/go-playground/validator/v10"
    "github.com/gofiber/fiber/v3"
)

var (
    patientDocumentCode string = config.Config("mykad.ws.docType")
    myKadWSWithDash string = config.Config("mykad.ws.withDash")
    nricWSWithDash string = config.Config("ws.vesalius.nric.withDash")

    nricList []string = []string{}
)

func Test(c fiber.Ctx) error {
    return c.SendString("Hello World!")
}

// GetLogin
//
// @Tags Vesalius
// @Produce json
// @Success 200 {object} model.ResultToken
// @Router /vesalius/login [get]
func GetLogin(c fiber.Ctx) error {
    _, result, ex := ws.AuthenticationLogin()
    if ex != nil {
        return c.Status(fiber.StatusExpectationFailed).JSON(ex)
    }

    if result.Error.ErrorCode != "" {
        return c.Status(fiber.StatusExpectationFailed).JSON(result.Error)
    }

    return c.JSON(*result)
}

// GetLogout
//
// @Tags Vesalius
// @Produce json
// @Param        token   path      string  true  "Token"
// @Success 200 {object} model.ResultLogout
// @Router /vesalius/logout/{token} [get]
func GetLogout(c fiber.Ctx) error {
    token := c.Params("token")
    result, ex := ws.Logout(token)
    if ex != nil {
        return c.Status(fiber.StatusExpectationFailed).JSON(ex)
    }

    if result.Error.ErrorCode != "" {
        return c.Status(fiber.StatusExpectationFailed).JSON(result.Error)
    }

    return c.JSON(*result)
}

// GetPatientDataByNRIC
//
// @Tags Vesalius
// @Produce json
// @Param        nric   path      string  true  "NRIC"
// @Success 200 {object} model.Patient
// @Router /vesalius/patient-data-by-nric/{nric} [get]
func GetPatientDataByNRIC(c fiber.Ctx) error {
    nric := c.Params("nric")
    localPrn := ""
    if strings.EqualFold(nricWSWithDash, "Y") {
        localPrn = nric
    } else {
        localPrn = strings.ReplaceAll(nric, "-", "")
    }

    result, ex := ws.PatientGetPatientData(localPrn)
    if ex != nil {
        return c.Status(fiber.StatusExpectationFailed).JSON(ex)
    }

    if result.Error.ErrorCode != "" {
        return c.Status(fiber.StatusExpectationFailed).JSON(result.Error)
    }

    if result.Patients == nil {
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    if len(result.Patients) > 1 {
        we := model.VesaliusWSException{
            Code:    "99",
            Message: "More than 1 Patient Found",
        }
        return c.JSON(we)
    }

    patientData := result.Patients[0]
    if patientData.Prn == localPrn {
        return c.JSON(patientData)
    }

    if patientData.Document != nil {
        patientIDValue := ""
        for _, patientDoc := range patientData.Document {
            if strings.EqualFold(strings.TrimSpace(patientDoc.Code), patientDocumentCode) {
                patientIDValue = patientDoc.Value
            }
        }

        if patientIDValue != "" {
            if strings.EqualFold(strings.TrimSpace(patientIDValue), localPrn) {
                return c.JSON(patientData)
            } else {
                return c.Status(fiber.StatusNoContent).SendString("")
            }
        } else {
            return c.Status(fiber.StatusNoContent).SendString("")
        }
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}

// GetPatientDataByPRN
//
// @Tags Vesalius
// @Produce json
// @Param        prn   path      string  true  "PRN"
// @Success 200 {object} model.Patient
// @Router /vesalius/patient-data-by-prn/{prn} [get]
func GetPatientDataByPRN(c fiber.Ctx) error {
    prn := c.Params("prn")
    localPrn := prn
    result, ex := ws.PatientGetPatientData(localPrn)
    if ex != nil {
        return c.Status(fiber.StatusExpectationFailed).JSON(ex)
    }

    if result.Error.ErrorCode != "" {
        return c.Status(fiber.StatusExpectationFailed).JSON(result.Error)
    }

    if result.Patients == nil {
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    if len(result.Patients) > 1 {
        we := model.VesaliusWSException{
            Code:    "99",
            Message: "More than 1 Patient Found",
        }
        return c.JSON(we)
    }

    patientData := result.Patients[0]
    if patientData.Prn == localPrn {
        return c.JSON(patientData)
    }

    if patientData.Document != nil {
        patientIDValue := ""
        for _, patientDoc := range patientData.Document {
            if strings.EqualFold(strings.TrimSpace(patientDoc.Code), patientDocumentCode) {
                patientIDValue = patientDoc.Value
            }
        }

        if patientIDValue != "" {
            if strings.EqualFold(strings.TrimSpace(patientIDValue), localPrn) {
                return c.JSON(patientData)
            } else {
                return c.Status(fiber.StatusNoContent).SendString("")
            }
        } else {
            return c.Status(fiber.StatusNoContent).SendString("")
        }
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}

// GetPatientData
//
// @Tags Vesalius
// @Produce json
// @Param        prn   path      string  true  "PRN"
// @Success 200 {object} model.Patient
// @Router /vesalius/patient-data/{prn} [get]
func GetPatientData(c fiber.Ctx) error {
    prn := c.Params("prn")
    localPrn := ""
    if strings.EqualFold(myKadWSWithDash, "Y") {
        localPrn = prn
    } else {
        localPrn = strings.ReplaceAll(prn, "-", "")
    }

    result, ex := ws.PatientGetPatientData(localPrn)
    if ex != nil {
        return c.Status(fiber.StatusExpectationFailed).JSON(ex)
    }

    if result.Error.ErrorCode != "" {
        return c.Status(fiber.StatusExpectationFailed).JSON(result.Error)
    }

    if result.Patients == nil {
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    if len(result.Patients) > 1 {
        we := model.VesaliusWSException{
            Code:    "99",
            Message: "More than 1 Patient Found",
        }
        return c.JSON(we)
    }

    patientData := result.Patients[0]
    if patientData.Prn == localPrn {
        return c.JSON(patientData)
    }

    if patientData.Document != nil {
        patientIDValue := ""
        for _, patientDoc := range patientData.Document {
            if strings.EqualFold(strings.TrimSpace(patientDoc.Code), patientDocumentCode) {
                patientIDValue = patientDoc.Value
            }
        }

        if patientIDValue != "" {
            if strings.EqualFold(strings.TrimSpace(patientIDValue), localPrn) {
                return c.JSON(patientData)
            } else {
                return c.Status(fiber.StatusNoContent).SendString("")
            }
        } else {
            return c.Status(fiber.StatusNoContent).SendString("")
        }
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}

// UpdateExstingPatient
//
// @Tags Vesalius
// @Produce json
// @Param request body dto.PostCreateNewPatientData true "Update Existing Patient"
// @Param        prn   path      string  true  "PRN"
// @Success 200 {object} model.Patient
// @Router /vesalius/updateExstingPatient/{prn} [post]
func UpdateExstingPatient(c fiber.Ctx) error {
    prn := c.Params("prn")
    request := new(dto.PostCreateNewPatientData)
    if err := c.Bind().Body(request); err != nil {
        if validationErrors, ok := err.(validator.ValidationErrors); ok {
            errs := utils.GetValidationErrors(validationErrors)
            if errs != nil {
                return c.Status(fiber.StatusNoContent).SendString("")
            }
        }

        return c.Status(fiber.StatusNoContent).SendString("")
    }

    localOperationFlag := "U"
    result, _ := ws.ProcessPatientBiodata(prn, request.Name, request.DocNo, request.DOB, request.Sex,
        request.Address1, request.Address2, request.Address3, request.PostCode, request.CityState,
        request.Contact, request.WorkstationCode, localOperationFlag)

    if result.Patient.Prn == "" {
        utils.LogError(fmt.Errorf("patient PRN empty for PRN %s", prn))
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    patient := result.Patient
    return c.JSON(patient)
}

// CreateNewPatient
//
// @Tags Vesalius
// @Produce json
// @Param request body dto.PostCreateNewPatientData true "Create New Patient"
// @Success 200 {object} model.Patient
// @Router /vesalius/createNewPatient [post]
func CreateNewPatient(c fiber.Ctx) error {
    request := new(dto.PostCreateNewPatientData)
    if err := c.Bind().Body(request); err != nil {
        if validationErrors, ok := err.(validator.ValidationErrors); ok {
            errs := utils.GetValidationErrors(validationErrors)
            if errs != nil {
                return c.Status(fiber.StatusNoContent).SendString("")
            }
        }

        return c.Status(fiber.StatusNoContent).SendString("")
    }

    isNRICFound := false
    for _, strNRIC := range nricList {
        if strings.EqualFold(strNRIC, request.DocNo) {
            isNRICFound = true
            break
        }
    }

    if isNRICFound {
        utils.LogInfo(fmt.Sprintf("NRIC %s found", request.DocNo))
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    nricList = append(nricList, request.DocNo)
    localPrn := ""
    localOperationFlag := "I"
    result, ex := ws.ProcessPatientBiodata(localPrn, request.Name, request.DocNo, request.DOB, request.Sex,
        request.Address1, request.Address2, request.Address3, request.PostCode, request.CityState,
        request.Contact, request.WorkstationCode, localOperationFlag)

    if ex != nil {
        pos := slices.Index(nricList, request.DocNo)
        if pos != -1 {
            nricList = slices.Delete(nricList, pos, pos+1)
        }

        return c.Status(fiber.StatusExpectationFailed).JSON(ex)
    }

    if result.Error.ErrorCode != "" {
        pos := slices.Index(nricList, request.DocNo)
        if pos != -1 {
            nricList = slices.Delete(nricList, pos, pos+1)
        }

        return c.Status(fiber.StatusExpectationFailed).JSON(result.Error)
    }

    if result.Patient.Prn == "" {
        pos := slices.Index(nricList, request.DocNo)
        if pos != -1 {
            nricList = slices.Delete(nricList, pos, pos+1)
        }

        utils.LogError(fmt.Errorf("no PRN returned for NRIC %s", request.DocNo))
        return c.Status(fiber.StatusNoContent).SendString("")
    }

    patient := result.Patient
    pos := slices.Index(nricList, request.DocNo)
    if pos != -1 {
        nricList = slices.Delete(nricList, pos, pos+1)
    }

    return c.JSON(patient)
}

// GetPatientData
//
// @Tags Vesalius
// @Produce json
// @Param        prn   path      string  true  "PRN"
// @Success 200 {array} model.Appointment
// @Router /vesalius/future-appointments/{prn} [get]
func GetFutureAppointments(c fiber.Ctx) error {
    prn := c.Params("prn")
    result, _ := ws.AppointmentGetFutureAppointments(prn)
    if result.Appointments != nil {
        return c.JSON(result.Appointments)
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}

// GetNextAvailableSlots
//
// @Tags Vesalius
// @Produce json
// @Param request body dto.PostNextAvailableSlotsDto true "Get Next Available Slots"
// @Param        prn   path      string  true  "PRN"
// @Success 200 {array} model.Slot
// @Router /vesalius/get-next-available-slots/{prn} [post]
func GetNextAvailableSlots(c fiber.Ctx) error {
    prn := c.Params("prn")
    request := new(dto.PostNextAvailableSlotsDto)
    if err := c.Bind().Body(request); err != nil {
        if validationErrors, ok := err.(validator.ValidationErrors); ok {
            errs := utils.GetValidationErrors(validationErrors)
            if errs != nil {
                return c.Status(fiber.StatusNoContent).SendString("")
            }
        }

        return c.Status(fiber.StatusNoContent).SendString("")
    }

    result, _ := ws.AppointmentGetNextAvailableSlots(prn, request.SpecialtyCode, request.MCR, request.StartDate, request.StartTime, request.CaseType)
    if result.Slots != nil {
        return c.JSON(result.Slots)
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}

// GetMakeAppointment
//
// @Tags Vesalius
// @Produce json
// @Param request body dto.PostMakeAppointmentDto true "Make Appointment"
// @Param        prn   path      string  true  "PRN"
// @Success 200 {object} model.AppointmentBookingConfirmation
// @Router /vesalius/make-appointment/{prn} [post]
func GetMakeAppointment(c fiber.Ctx) error {
    prn := c.Params("prn")
    request := new(dto.PostMakeAppointmentDto)
    if err := c.Bind().Body(request); err != nil {
        if validationErrors, ok := err.(validator.ValidationErrors); ok {
            errs := utils.GetValidationErrors(validationErrors)
            if errs != nil {
                return c.Status(fiber.StatusNoContent).SendString("")
            }
        }

        return c.Status(fiber.StatusNoContent).SendString("")
    }

    result, ex := ws.AppointmentMakeAppointment(prn, request.SlotNumber, request.CaseType)
    if ex != nil {
        return c.JSON(ex)
    }

    if result.AppointmentBookingConfirmation.AppointmentNumber != "" {
        return c.JSON(result.AppointmentBookingConfirmation)
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}

// GetChangeAppointment
//
// @Tags Vesalius
// @Produce json
// @Param request body dto.PostChangeAppointmentDto true "Change Appointment"
// @Param        prn   path      string  true  "PRN"
// @Success 200 {object} model.AppointmentChangeConfirmation
// @Router /vesalius/change-appointment/{prn} [post]
func GetChangeAppointment(c fiber.Ctx) error {
    prn := c.Params("prn")
    request := new(dto.PostChangeAppointmentDto)
    if err := c.Bind().Body(request); err != nil {
        if validationErrors, ok := err.(validator.ValidationErrors); ok {
            errs := utils.GetValidationErrors(validationErrors)
            if errs != nil {
                return c.Status(fiber.StatusNoContent).SendString("")
            }
        }

        return c.Status(fiber.StatusNoContent).SendString("")
    }

    result, ex := ws.AppointmentChangeAppointment(prn, request.SlotNumber, request.AppointmentNumber, request.Reason)
    if ex != nil {
        return c.JSON(ex)
    }

    if result.AppointmentChangeConfirmation.AppointmentNumber != "" {
        return c.JSON(result.AppointmentChangeConfirmation)
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}

// GetCancelAppointment
//
// @Tags Vesalius
// @Produce json
// @Param request body dto.PostCancelAppointmentDto true "Cancel Appointment"
// @Param        prn   path      string  true  "PRN"
// @Success 200 {object} model.AppointmentCancelConfirmation
// @Router /vesalius/cancel-appointment/{prn} [post]
func GetCancelAppointment(c fiber.Ctx) error {
    prn := c.Params("prn")
    request := new(dto.PostCancelAppointmentDto)
    if err := c.Bind().Body(request); err != nil {
        if validationErrors, ok := err.(validator.ValidationErrors); ok {
            errs := utils.GetValidationErrors(validationErrors)
            if errs != nil {
                return c.Status(fiber.StatusNoContent).SendString("")
            }
        }

        return c.Status(fiber.StatusNoContent).SendString("")
    }

    result, ex := ws.AppointmentCancelAppointment(prn, request.AppointmentNumber, request.Reason)
    if ex != nil {
        return c.JSON(ex)
    }

    if result.AppointmentCancelConfirmation.AppointmentNumber != "" {
        return c.JSON(result.AppointmentCancelConfirmation)
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}

// GetSpecialtyData
//
// @Tags Vesalius
// @Produce json
// @Success 200 {array} model.Specialty
// @Router /vesalius/specialty-data [get]
func GetSpecialtyData(c fiber.Ctx) error {
    result, _ := ws.AppointmentGetSpecialtyData()
    if result.Specialties != nil {
        return c.JSON(result.Specialties)
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}

// GetInpatientQueueListByMCR
//
// @Tags Vesalius
// @Produce json
// @Param        mcr   path      string  true  "MCR"
// @Success 200 {array} model.Inpatient
// @Router /vesalius/inpatient-queue-list/{mcr} [get]
func GetInpatientQueueListByMCR(c fiber.Ctx) error {
    mcr := c.Params("mcr")
    localVisitType := "I"
    result, _ := ws.GetInpatientQueueList(mcr, localVisitType)
    if result.Inpatients != nil {
        return c.JSON(result.Inpatients)
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}

// GetOutpatientQueueListByMCR
//
// @Tags Vesalius
// @Produce json
// @Param        mcr   path      string  true  "MCR"
// @Success 200 {array} model.Outpatient
// @Router /vesalius/outpatient-queue-list/{mcr} [get]
func GetOutpatientQueueListByMCR(c fiber.Ctx) error {
    mcr := c.Params("mcr")
    strVisitType := "O"
    result, _ := ws.GetOutpatientQueueList(mcr, strVisitType)
    if result.Outpatients != nil {
        return c.JSON(result.Outpatients)
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}

// GetInvestigationReport
//
// @Tags Vesalius
// @Produce json
// @Param        orderDate   path      string  true  "Order Date"
// @Success 200 {array} model.Investigation
// @Router /vesalius/get-investigation-report/{orderDate} [get]
func GetInvestigationReport(c fiber.Ctx) error {
    orderDate := c.Params("orderDate")
    strInvestigationType := "ALL"
    result, _ := ws.GetInvestigationReport(orderDate, strInvestigationType)
    if result.Investigations != nil {
        return c.JSON(result.Investigations)
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}

// GetDoctorToDoNotification
//
// @Tags Vesalius
// @Produce json
// @Param        mcr   path      string  true  "MCR"
// @Success 200 {array} model.DoctorTodoNotification
// @Router /vesalius/get-doctor-todo-notification/{mcr} [get]
func GetDoctorToDoNotification(c fiber.Ctx) error {
    mcr := c.Params("mcr")
    strNotificationType := "ALL"
    result, _ := ws.GetDoctorToDoNotification(mcr, strNotificationType)
    if result.DoctorTodoNotifications != nil {
        return c.JSON(result.DoctorTodoNotifications)
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}

// ProcessDoctorToDoAcknowledge
//
// @Tags Vesalius
// @Produce json
// @Param request body dto.PostProcessDoctorToDoAcknowledgeDto true "Process Doctor To Do Acknowledge"
// @Param        mcr   path      string  true  "MCR"
// @Success 200 {object} model.ProcessDoctorToDoAck
// @Router /vesalius/process-doctor-todo-ack/{mcr} [post]
func ProcessDoctorToDoAcknowledge(c fiber.Ctx) error {
    mcr := c.Params("mcr")
    request := new(dto.PostProcessDoctorToDoAcknowledgeDto)
    if err := c.Bind().Body(request); err != nil {
        if validationErrors, ok := err.(validator.ValidationErrors); ok {
            errs := utils.GetValidationErrors(validationErrors)
            if errs != nil {
                return c.Status(fiber.StatusNoContent).SendString("")
            }
        }

        return c.Status(fiber.StatusNoContent).SendString("")
    }

    result, ex := ws.ProcessDoctorToDoAcknowledge(mcr, request.NotificationType, request.AccessionNo, request.Remark)
    if ex == nil {
        if result.Error.ErrorCode != "" {
            o := model.ProcessDoctorToDoAck{
                Code:    result.Error.ErrorCode,
                Message: result.Error.ErrorMessage,
            }
            return c.JSON(o)
        }

        if result.Success.Code != "" {
            o := model.ProcessDoctorToDoAck{
                Code:    result.Success.Code,
                Message: result.Success.Message,
            }
            return c.JSON(o)
        }
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}

// ProcessDoctorReviewInvestigation
//
// @Tags Vesalius
// @Produce json
// @Param request body dto.PostProcessDoctorReviewInvestigationDto true "Process Doctor Review Investigation"
// @Param        mcr   path      string  true  "MCR"
// @Success 200 {object} model.ProcessDoctorToDoAck
// @Router /vesalius/process-doctor-review-investigation/{mcr} [post]
func ProcessDoctorReviewInvestigation(c fiber.Ctx) error {
    mcr := c.Params("mcr")
    request := new(dto.PostProcessDoctorReviewInvestigationDto)
    if err := c.Bind().Body(request); err != nil {
        if validationErrors, ok := err.(validator.ValidationErrors); ok {
            errs := utils.GetValidationErrors(validationErrors)
            if errs != nil {
                return c.Status(fiber.StatusNoContent).SendString("")
            }
        }

        return c.Status(fiber.StatusNoContent).SendString("")
    }

    result, ex := ws.ProcessDoctorReviewInvestigation(mcr, request.PRN, request.AccessionNo, request.ReviewDoctor, request.ReviewDate, request.ReviewTime)
    if ex == nil {
        if result.Error.ErrorCode != "" {
            o := model.ProcessDoctorToDoAck{
                Code:    result.Error.ErrorCode,
                Message: result.Error.ErrorMessage,
            }
            return c.JSON(o)
        }

        if result.Success.Code != "" {
            o := model.ProcessDoctorToDoAck{
                Code:    result.Success.Code,
                Message: result.Success.Message,
            }
            return c.JSON(o)
        }
    }

    return c.Status(fiber.StatusNoContent).SendString("")
}