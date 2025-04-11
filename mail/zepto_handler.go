package mail

import (
	"fmt"
	"net/http"
	"os"

	"github.com/jiyamathias/zeptomail"
)

func Handler(title, email, htmlBody string) {

	token := os.Getenv("ZOHO_MAIL_TOKEN")

	if token == "" {
		fmt.Println("ZOHO_MAIL_TOKEN is not set")
		return
	}
	//	zeptomailToken := "Zoho-enczapikey wSsVR61y/RTzCq90mGf/Iuc/zVVQUl3yEk0uiwCh6XP5GKzG/MdvlBDLUAeiTqcWFjNuFzBHrbh4kR1W0TcKho4lmA0BDiiF9mqRe1U4J3x17qnvhDzJWGVVlxWALoMLxgxtnGZlEM8m+g=="
	client := zeptomail.New(*http.DefaultClient, token)

	req := zeptomail.SendHTMLEmailReq{
		To: []zeptomail.SendEmailTo{
			{
				EmailAddress: zeptomail.EmailAddress{
					Address: email,
					Name:    email,
				},
			},
		},
		From: zeptomail.EmailAddress{
			Address: "noreply@payton.com.ng",
			Name:    "Payton",
		},
		Subject:  title,
		Htmlbody: htmlBody,
	}
	res, err := client.SendHTMLEmail(req)
	if err != nil {
		fmt.Printf("This is the error: %v", err.Error())
	}

	for _, e := range res.Data {
		fmt.Printf("response message: %v\n", e.Message)
	}
}
