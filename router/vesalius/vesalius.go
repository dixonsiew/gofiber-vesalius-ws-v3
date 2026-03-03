package vesalius

import (
    "vesaliusws/controller/vesalius"

    "github.com/gofiber/fiber/v3"
)

func SetupRoutes(router fiber.Router) {
    api := router.Group("/vesalius")
    api.Get("/test", vesalius.Test)
    api.Get("/login", vesalius.GetLogin)
    api.Get("/logout/:token", vesalius.GetLogout)
    api.Get("/patient-data-by-nric/:nric", vesalius.GetPatientDataByNRIC)
    api.Get("/patient-data-by-prn/:prn", vesalius.GetPatientDataByPRN)
    api.Get("/patient-data/:prn", vesalius.GetPatientData)
    api.Post("/updateExstingPatient/:prn", vesalius.UpdateExstingPatient)
    api.Post("/createNewPatient", vesalius.CreateNewPatient)
    api.Get("/future-appointments/:prn", vesalius.GetFutureAppointments)
    api.Post("/get-next-available-slots/:prn", vesalius.GetNextAvailableSlots)
    api.Post("/make-appointment/:prn", vesalius.GetMakeAppointment)
    api.Post("/change-appointment/:prn", vesalius.GetChangeAppointment)
    api.Post("/cancel-appointment/:prn", vesalius.GetCancelAppointment)
    api.Get("/specialty-data", vesalius.GetSpecialtyData)
    api.Get("/inpatient-queue-list/:mcr", vesalius.GetInpatientQueueListByMCR)
    api.Get("/outpatient-queue-list/:mcr", vesalius.GetOutpatientQueueListByMCR)
    api.Get("/get-investigation-report/:orderDate", vesalius.GetInvestigationReport)
    api.Get("/get-doctor-todo-notification/:mcr", vesalius.GetDoctorToDoNotification)
    api.Get("/process-doctor-todo-ack/:mcr", vesalius.ProcessDoctorToDoAcknowledge)
    api.Get("/process-doctor-review-investigation/:mcr", vesalius.ProcessDoctorReviewInvestigation)
}