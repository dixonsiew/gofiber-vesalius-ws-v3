package utils

import (
    "fmt"
    "os"
    "strings"

    "github.com/go-playground/validator/v10"
    "github.com/go-resty/resty/v2"
    "github.com/gofiber/fiber/v3"
    "github.com/rs/zerolog"
    "github.com/ztrue/tracerr"
)

type StructValidator struct {
    Xvalidate *validator.Validate
}

func (v *StructValidator) Validate(out any) error {
    return v.Xvalidate.Struct(out)
}

var (
    Logger       zerolog.Logger
    iLogger      zerolog.Logger
    client       *resty.Client
)

func SetClient() {
    client = resty.New()
}

func SetLogger(runLogFile *os.File) {
    multi := zerolog.MultiLevelWriter(os.Stdout, runLogFile)
    Logger = zerolog.New(multi).Level(zerolog.ErrorLevel).With().Timestamp().Caller().Logger()

    iLogger = zerolog.New(os.Stdout).Level(zerolog.DebugLevel).With().Timestamp().Logger()
}

func GetValidationErrors(errs validator.ValidationErrors) error {
    if len(errs) > 0 {
        errMsgs := make([]string, 0)
        for _, err := range errs {
            errMsgs = append(errMsgs, fmt.Sprintf(
                "[%s]: '%v' | Needs to implement '%s'",
                err.Field(),
                err.Value(),
                err.Tag(),
            ))
        }

        return &fiber.Error{
            Code:    fiber.ErrBadRequest.Code,
            Message: strings.Join(errMsgs, " and "),
        }
    }

    return nil
}

func GetErrors(errs []error) string {
    ls := []string{}
    for _, err := range errs {
        ls = append(ls, err.Error())
    }

    return strings.Join(ls, "|")
}

func GetR(action string) *resty.Request {
    return client.R().
        SetHeader("Content-Type", "text/xml; charset=utf-8").
        SetHeader("SOAPAction", fmt.Sprintf("urn:%s", action))
}

func GetXmlResult(body string) []byte {
    i := strings.Index(body, "<ns:return>")
    j := strings.Index(body, "</ns:return>")
    content := body[11+i : j]
    content = strings.ReplaceAll(content, "&lt;", "<")
    content = strings.ReplaceAll(content, "&gt;", ">")
    content = strings.ReplaceAll(content, `encoding="UTF-8">`, `encoding="UTF-8"?>`)
    LogInfo(content)
    bx := []byte(content)
    return bx
}

func CatchPanic(funcName string) {
    if err := recover(); err != nil {
        LogError(fmt.Errorf("recovered from panic -%s:%v", funcName, err))
    }
}

func LogError(err error) {
    if strings.Contains(err.Error(), "The process cannot access the file because it is being used by another process") ||
        strings.Contains(err.Error(), "The system cannot find the file specified") {
        return
    }

    ex := tracerr.Wrap(err)
    Logger.Err(err).Msg(tracerr.Sprint(ex))
}

func LogInfo(s string) {
    iLogger.Info().Msg(s)
}