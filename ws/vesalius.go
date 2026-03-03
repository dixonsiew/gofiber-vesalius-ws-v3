package ws

import (
    "encoding/xml"
    "fmt"
    "strings"
    "time"
    "vesaliusws/config"
    "vesaliusws/model"
    "vesaliusws/utils"

    "github.com/gofiber/fiber/v3"
)

var (
    vesaliusServerBaseUrl     string = config.Config("ws.vesalius.server_baseurl")
    vesaliusServerCompanyCode string = config.Config("ws.vesalius.server_companycode")
    vesaliusServerSystemCode  string = config.Config("ws.vesalius.server_systemcode")
    vesaliusServerPassword    string = config.Config("ws.vesalius.server_password")
    myKadWSNationality        string = config.Config("mykad.ws.nationality")
    myKadWSChargeCategory     string = config.Config("mykad.ws.chargeCategory")
    myKadWSPaymentClass       string = config.Config("mykad.ws.paymentClass")
    myKadWSDocType            string = config.Config("mykad.ws.docType")
    myKadWSResident           string = config.Config("mykad.ws.resident")
    myKadWSCountryCode        string = config.Config("mykad.ws.countryCode")
    myKadWSWithDash           string = config.Config("mykad.ws.withDash")
)

func AuthenticationLogin() (string, *model.ResultToken, *model.VesaliusWSException) {
    var token string = ""
    var result *model.ResultToken = new(model.ResultToken)
    var ex *model.VesaliusWSException
    url := fmt.Sprintf("%sAUTHENTICATION/Login.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("login")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:login>
                <axi:company_code>%s</axi:company_code>
                <axi:system_code>%s</axi:system_code>
                <axi:password>%s</axi:password>
            </axi:login>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, vesaliusServerCompanyCode, vesaliusServerSystemCode, vesaliusServerPassword)
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return token, result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return token, result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return token, result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    token = result.Token.TokenNumber
    return token, result, ex
}

func Logout(token string) (*model.ResultLogout, *model.VesaliusWSException) {
    var result *model.ResultLogout = new(model.ResultLogout)
    var ex *model.VesaliusWSException
    url := fmt.Sprintf("%sAUTHENTICATION/Logout.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("Logout")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:Logout>
                <axi:token_number>%s</axi:token_number>
            </axi:Logout>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, token)
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func ProcessPatientBiodata(prn string, name string, nric string, dob string, sex string,
    address1 string, address2 string, address3 string, postalCode string, cityState string,
    contact string, workstationCode string, operationFlag string) (*model.ResultPatient, *model.VesaliusWSException) {
    var result *model.ResultPatient = new(model.ResultPatient)
    var ex *model.VesaliusWSException
    localToken, resx, ex := AuthenticationLogin()
    if ex != nil {
        return result, ex
    }

    if resx.Error.ErrorCode != "" {
        return result, ex
    }

    defer defLogout(localToken)

    sleep()
    localPrn := prn
    localDocType := myKadWSDocType
    localDocNo := ""
    if strings.EqualFold(myKadWSWithDash, "Y") {
        localDocNo = nric
    } else {
        localDocNo = strings.ReplaceAll(nric, "-", "")
    }

    localTitle := ""
    localFirstName := ""
    localMiddleName := ""
    if len(name) > 50 {
        localFirstName = name[:49]
        localMiddleName = name[49:]
    } else {
        localFirstName = name
        localMiddleName = ""
    }

    localLastName := ""
    localIsResident := myKadWSResident
    localDOB := dob
    localSex := sex
    localContact := contact
    localAddress1 := address1
    localAddress2 := address2
    localAddress3 := address3
    localPostalCode := postalCode
    localCityState := cityState
    localNationality := myKadWSNationality
    localChargeCategory := myKadWSChargeCategory
    localPaymentClass := myKadWSPaymentClass
    localOperationFlag := operationFlag
    localCompanyCode := vesaliusServerCompanyCode
    localWorkstationCode := workstationCode
    localImageRefNo := ""
    localCountryCode := myKadWSCountryCode

    url := fmt.Sprintf("%sPATIENT/ProcessPatientBiodata.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("processPatientBiodata")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:processPatientBiodata>
                <axi:token_number>%s</axi:token_number>
                <axi:prn>%s</axi:prn>
                <axi:document_type>%s</axi:document_type>
                <axi:document_no>%s</axi:document_no>
                <axi:title>%s</axi:title>
                <axi:first_name>%s</axi:first_name>
                <axi:middle_name>%s</axi:middle_name>
                <axi:last_name>%s</axi:last_name>
                <axi:resident>%s</axi:resident>
                <axi:dob>%s</axi:dob>
                <axi:sex>%s</axi:sex>
                <axi:contact>%s</axi:contact>
                <axi:address1>%s</axi:address1>
                <axi:address2>%s</axi:address2>
                <axi:address3>%s</axi:address3>
                <axi:postal_code>%s</axi:postal_code>
                <axi:city_state>%s</axi:city_state>
                <axi:nationality>%s</axi:nationality>
                <axi:charge_category>%s</axi:charge_category>
                <axi:payment_class>%s</axi:payment_class>
                <axi:operation_flag>%s</axi:operation_flag>
                <axi:company_code>%s</axi:company_code>
                <axi:workstation_code>%s</axi:workstation_code>
                <axi:image_ref_no>%s</axi:image_ref_no>
                <axi:country_code>%s</axi:country_code>
                <axi:email>%s</axi:email>
            </axi:processPatientBiodata>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, localToken, localPrn, localDocType, localDocNo, localTitle,
        localFirstName, localMiddleName, localLastName, localIsResident, localDOB,
        localSex, localContact, localAddress1, localAddress2, localAddress3,
        localPostalCode, localCityState, localNationality, localChargeCategory, localPaymentClass,
        localOperationFlag, localCompanyCode, localWorkstationCode, localImageRefNo, localCountryCode, "")
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func PatientGetPatientData(prn string) (*model.ResultListPatient, *model.VesaliusWSException) {
    var result *model.ResultListPatient = new(model.ResultListPatient)
    var ex *model.VesaliusWSException
    url := fmt.Sprintf("%sPATIENT/GetPatientData.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("getPatientData")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:getPatientData>
                <axi:prn>%s</axi:prn>
            </axi:getPatientData>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, prn)
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func AppointmentGetFutureAppointments(prn string) (*model.ResultListAppointment, *model.VesaliusWSException) {
    var result *model.ResultListAppointment = new(model.ResultListAppointment)
    var ex *model.VesaliusWSException
    localToken, resx, ex := AuthenticationLogin()
    if ex != nil {
        return result, ex
    }

    if resx.Error.ErrorCode != "" {
        return result, ex
    }

    defer defLogout(localToken)

    sleep()
    url := fmt.Sprintf("%sAPPOINTMENT/getFutureAppointment.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("getFutureAppointment")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:getFutureAppointment>
                <axi:prn>%s</axi:prn>
                <axi:company_code>%s</axi:company_code>
                <axi:token_number>%s</axi:token_number>
            </axi:getFutureAppointment>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, prn, vesaliusServerCompanyCode, localToken)
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func AppointmentGetNextAvailableSlots(prn string, specialtyCode string, mcr string, startDate string, startTime string, caseType string) (*model.ResultListSlot, *model.VesaliusWSException) {
    var result *model.ResultListSlot = new(model.ResultListSlot)
    var ex *model.VesaliusWSException
    localToken, resx, ex := AuthenticationLogin()
    if ex != nil {
        return result, ex
    }

    if resx.Error.ErrorCode != "" {
        return result, ex
    }

    defer defLogout(localToken)

    sleep()
    url := fmt.Sprintf("%sAPPOINTMENT/getNextAvailableSlots.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("getNextAvailableSlots")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:getNextAvailableSlots>
                <axi:token_number>%s</axi:token_number>
                <axi:prn>%s</axi:prn>
                <axi:personid>%s</axi:personid>
                <axi:company_code>%s</axi:company_code>
                <axi:specialty_code>%s</axi:specialty_code>
                <axi:start_date>%s</axi:start_date>
                <axi:start_time>%s</axi:start_time>
                <axi:case_type>%s</axi:case_type>
                <axi:mcr>%s</axi:mcr>
            </axi:getNextAvailableSlots>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, localToken, prn, "", vesaliusServerCompanyCode, specialtyCode, startDate, startTime, caseType, mcr)
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func AppointmentMakeAppointment(prn string, slotNumber string, caseType string) (*model.ResultAppointmentBookingConfirmation, *model.VesaliusWSException) {
    var result *model.ResultAppointmentBookingConfirmation = new(model.ResultAppointmentBookingConfirmation)
    var ex *model.VesaliusWSException
    localToken, resx, ex := AuthenticationLogin()
    if ex != nil {
        return result, ex
    }

    if resx.Error.ErrorCode != "" {
        return result, ex
    }

    defer defLogout(localToken)

    sleep()
    url := fmt.Sprintf("%sAPPOINTMENT/makeAppointment.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("MakeAppointment")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:MakeAppointment>
                <axi:prn>%s</axi:prn>
                <axi:slot_number>%s</axi:slot_number>
                <axi:company_code>%s</axi:company_code>
                <axi:case_type>%s</axi:case_type>
                <axi:token_number>%s</axi:token_number>
                <axi:reason_code>%s</axi:reason_code>
                <axi:remark>%s</axi:remark>
                <axi:mobile_app>%s</axi:mobile_app>
            </axi:MakeAppointment>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, prn, slotNumber, vesaliusServerCompanyCode, caseType, localToken, "", "", "Y")
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func AppointmentChangeAppointment(prn string, slotNumber string, appointmentNumber string, reason string) (*model.ResultAppointmentChangeConfirmation, *model.VesaliusWSException) {
    var result *model.ResultAppointmentChangeConfirmation = new(model.ResultAppointmentChangeConfirmation)
    var ex *model.VesaliusWSException
    localToken, resx, ex := AuthenticationLogin()
    if ex != nil {
        return result, ex
    }

    if resx.Error.ErrorCode != "" {
        return result, ex
    }

    defer defLogout(localToken)

    sleep()
    url := fmt.Sprintf("%sAPPOINTMENT/changeAppointment.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("ChangeAppointment")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:ChangeAppointment>
                <axi:prn>%s</axi:prn>
                <axi:appointment_number>%s</axi:appointment_number>
                <axi:company_code>%s</axi:company_code>
                <axi:slot_number>%s</axi:slot_number>
                <axi:token_number>%s</axi:token_number>
                <axi:reason>%s</axi:reason>
                <axi:mobile_app>%s</axi:mobile_app>
            </axi:ChangeAppointment>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, prn, appointmentNumber, vesaliusServerCompanyCode, slotNumber, localToken, reason, "Y")
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func AppointmentCancelAppointment(prn string, appointmentNumber string, reason string) (*model.ResultAppointmentCancelConfirmation, *model.VesaliusWSException) {
    var result *model.ResultAppointmentCancelConfirmation = new(model.ResultAppointmentCancelConfirmation)
    var ex *model.VesaliusWSException
    localToken, resx, ex := AuthenticationLogin()
    if ex != nil {
        return result, ex
    }

    if resx.Error.ErrorCode != "" {
        return result, ex
    }

    defer defLogout(localToken)

    sleep()
    url := fmt.Sprintf("%sAPPOINTMENT/cancelAppointment.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("CancelAppointment")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:CancelAppointment>
                <axi:prn>%s</axi:prn>
                <axi:appointment_number>%s</axi:appointment_number>
                <axi:company_code>%s</axi:company_code>
                <axi:token_number>%s</axi:token_number>
                <axi:reason>%s</axi:reason>
            </axi:CancelAppointment>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, prn, appointmentNumber, vesaliusServerCompanyCode, localToken, reason)
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func AppointmentGetSpecialtyData() (*model.ResultListSpecialty, *model.VesaliusWSException) {
    var result *model.ResultListSpecialty = new(model.ResultListSpecialty)
    var ex *model.VesaliusWSException
    localToken, resx, ex := AuthenticationLogin()
    if ex != nil {
        return result, ex
    }

    if resx.Error.ErrorCode != "" {
        return result, ex
    }

    defer defLogout(localToken)

    sleep()
    url := fmt.Sprintf("%sAPPOINTMENT/GetSpecialtyData.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("GetSpecialtyData")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:GetSpecialtyData>
                <axi:token_number>%s</axi:token_number>
                <axi:company_code>%s</axi:company_code>
            </axi:GetSpecialtyData>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, localToken, vesaliusServerCompanyCode)
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func GetOutpatientQueueList(mcr string, visitType string) (*model.ResultListOutpatient, *model.VesaliusWSException) {
    var result *model.ResultListOutpatient = new(model.ResultListOutpatient)
    var ex *model.VesaliusWSException
    localToken, resx, ex := AuthenticationLogin()
    if ex != nil {
        return result, ex
    }

    if resx.Error.ErrorCode != "" {
        return result, ex
    }

    defer defLogout(localToken)

    sleep()
    url := fmt.Sprintf("%sPATIENT/GetPatientQueueList.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("getPatientQueueList")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:getPatientQueueList>
                <axi:token_number>%s</axi:token_number>
                <axi:company_code>%s</axi:company_code>
                <axi:mcr>%s</axi:mcr>
                <axi:visit_type>%s</axi:visit_type>
            </axi:getPatientQueueList>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, localToken, vesaliusServerCompanyCode, mcr, visitType)
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func GetInpatientQueueList(mcr string, visitType string) (*model.ResultListInpatient, *model.VesaliusWSException) {
    var result *model.ResultListInpatient = new(model.ResultListInpatient)
    var ex *model.VesaliusWSException
    localToken, resx, ex := AuthenticationLogin()
    if ex != nil {
        return result, ex
    }

    if resx.Error.ErrorCode != "" {
        return result, ex
    }

    defer defLogout(localToken)

    sleep()
    url := fmt.Sprintf("%sPATIENT/GetPatientQueueList.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("getPatientQueueList")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:getPatientQueueList>
                <axi:token_number>%s</axi:token_number>
                <axi:company_code>%s</axi:company_code>
                <axi:mcr>%s</axi:mcr>
                <axi:visit_type>%s</axi:visit_type>
            </axi:getPatientQueueList>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, localToken, vesaliusServerCompanyCode, mcr, visitType)
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func GetInvestigationReport(orderDate string, investigationType string) (*model.ResultListInvestigation, *model.VesaliusWSException) {
    var result *model.ResultListInvestigation = new(model.ResultListInvestigation)
    var ex *model.VesaliusWSException
    localToken, resx, ex := AuthenticationLogin()
    if ex != nil {
        return result, ex
    }

    if resx.Error.ErrorCode != "" {
        return result, ex
    }

    defer defLogout(localToken)

    sleep()
    url := fmt.Sprintf("%sclinical/GetInvestigationReport.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("GetInvestigationReport")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:GetInvestigationReport>
                <axi:token_no>%s</axi:token_no>
                <axi:company_code>%s</axi:company_code>
                <axi:investigation_type>%s</axi:investigation_type>
                <axi:account_no>%s</axi:account_no>
                <axi:prn>%s</axi:prn>
                <axi:date>%s</axi:date>
            </axi:GetInvestigationReport>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, localToken, vesaliusServerCompanyCode, investigationType, "", "", orderDate)
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func GetDoctorToDoNotification(mcr string, notificationType string) (*model.ResultListDoctorTodoNotification, *model.VesaliusWSException) {
    var result *model.ResultListDoctorTodoNotification = new(model.ResultListDoctorTodoNotification)
    var ex *model.VesaliusWSException
    localToken, resx, ex := AuthenticationLogin()
    if ex != nil {
        return result, ex
    }

    if resx.Error.ErrorCode != "" {
        return result, ex
    }

    defer defLogout(localToken)

    sleep()
    url := fmt.Sprintf("%sclinical/GetDoctorToDoNotification.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("GetDoctorToDoNotification")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:GetDoctorToDoNotification>
                <axi:company_code>%s</axi:company_code>
                <axi:token_number>%s</axi:token_number>
                <axi:notification>%s</axi:notification>
                <axi:doctor_mcr>%s</axi:doctor_mcr>
            </axi:GetDoctorToDoNotification>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, vesaliusServerCompanyCode, localToken, notificationType, mcr)
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func ProcessDoctorReviewInvestigation(mcr string, prn string, accessionNo string, reviewDoc string, reviewDate string, reviewTime string) (*model.ResultList, *model.VesaliusWSException) {
    var result *model.ResultList = new(model.ResultList)
    var ex *model.VesaliusWSException
    localToken, resx, ex := AuthenticationLogin()
    if ex != nil {
        return result, ex
    }

    if resx.Error.ErrorCode != "" {
        return result, ex
    }

    defer defLogout(localToken)

    sleep()
    url := fmt.Sprintf("%sCLINICAL/ProcessReviewInvestigation.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("ProcessReviewInvestigation")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:ProcessReviewInvestigation>
                <axi:token_no>%s</axi:token_no>
                <axi:company_code>%s</axi:company_code>
                <axi:prn>%s</axi:prn>
                <axi:accession_no>%s</axi:accession_no>
                <axi:review_doc>%s</axi:review_doc>
                <axi:review_date>%s</axi:review_date>
                <axi:review_time>%s</axi:review_time>
            </axi:ProcessReviewInvestigation>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, localToken, vesaliusServerCompanyCode, prn, accessionNo, reviewDoc, reviewDate, reviewTime)
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func ProcessDoctorToDoAcknowledge(mcr string, notificationType string, accessionNo string, remark string) (*model.ResultList, *model.VesaliusWSException) {
    var result *model.ResultList = new(model.ResultList)
    var ex *model.VesaliusWSException
    localToken, resx, ex := AuthenticationLogin()
    if ex != nil {
        return result, ex
    }

    if resx.Error.ErrorCode != "" {
        return result, ex
    }

    defer defLogout(localToken)

    sleep()
    url := fmt.Sprintf("%sCLINICAL/ProcessDoctorToDoAcknowledge.cfc", vesaliusServerBaseUrl)
    r := utils.GetR("ProcessDoctorToDoAcknowledge")
    envelope :=
        `
    <x:Envelope
        xmlns:x="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:axi="http://ws.apache.org/axis2">
        <x:Header/>
        <x:Body>
            <axi:ProcessDoctorToDoAcknowledge>
                <axi:company_code>%s</axi:company_code>
                <axi:token_number>%s</axi:token_number>
                <axi:type>%s</axi:type>
                <axi:doctor_mcr>%s</axi:doctor_mcr>
                <axi:accession_no>%s</axi:accession_no>
                <axi:remark>%s</axi:remark>
            </axi:ProcessDoctorToDoAcknowledge>
        </x:Body>
    </x:Envelope>
    `
    v := fmt.Sprintf(envelope, vesaliusServerCompanyCode, localToken, notificationType, mcr, accessionNo, remark)
    res, err := r.SetBody(v).Post(url)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: err.Error(),
        }
    }

    if res.StatusCode() != fiber.StatusOK {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: fmt.Errorf("SOAP Status %d", res.StatusCode()).Error(),
        }
    }

    bx := utils.GetXmlResult(res.String())
    err = xml.Unmarshal(bx, result)
    if err != nil {
        return result, &model.VesaliusWSException{
            Code:    "ERROR",
            Message: "No response data!",
        }
    }

    return result, ex
}

func sleep() {
    time.Sleep(1200 * time.Millisecond)
}

func defLogout(token string) {
    _, _ = Logout(token)
}
