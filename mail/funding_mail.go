package mail

import (
	gomail "gopkg.in/gomail.v2"
)

func FundingMail(name, amount, accountName, accountNumber, email string) error {
	body := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Funding Notification</title>
    <style>
        body {
            font-family: 'Arial', sans-serif;
            line-height: 1.6;
            color: #333;
            margin: 0;
            padding: 0;
        }
        .container {
            max-width: 600px;
            margin: 0 auto;
            background: #ffffff;
            border: 1px solid #ddd;
            border-radius: 8px;
        }
        .header {
            background: #28a745;
            color: #fff;
            padding: 20px;
            text-align: center;
            font-size: 24px;
            border-radius: 8px 8px 0 0;
        }
        .content {
            padding: 30px;
        }
        .details {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 4px;
            margin: 20px 0;
        }
        .details p {
            margin: 10px 0;
            border-bottom: 1px solid #eee;
            padding-bottom: 10px;
        }
        .details p:last-child {
            border-bottom: none;
        }
        .amount {
            font-size: 24px;
            color: #28a745;
            font-weight: bold;
        }
        .footer {
            background: #f1f1f1;
            text-align: center;
            padding: 15px;
            font-size: 12px;
            color: #666;
            border-radius: 0 0 8px 8px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            Successful Fund Transfer
        </div>
        <div class="content">
            <p>Dear ` + name + `,</p>
            <p>Your account has been successfully funded. Here are the transaction details:</p>
            
            <div class="details">
                <p><strong>Amount:</strong> <span class="amount">` + amount + `</span></p>
                <p><strong>Account Name:</strong> ` + accountName + `</p>
                <p><strong>Account Number:</strong> ` + accountNumber + `</p>
                <p><strong>Status:</strong> Successful</p>
            </div>
            
            <p>Thank you for using our services. If you have any questions, please don't hesitate to contact our support team.</p>
            
            <p>Best regards,<br>Your Bank Team</p>
        </div>
        <div class="footer">
            This is an automated message. Please do not reply to this email.
        </div>
    </div>
</body>
</html>`

	msg := gomail.NewMessage()
	msg.SetHeader("From", "info@payton.jitssolutions.com")
	msg.SetHeader("To", email)
	msg.SetHeader("Subject", "Successful Account Funding")
	msg.SetBody("text/html", body)

	dialer := gomail.NewDialer(
		"payton.jitssolutions.com",
		465,
		"info@payton.jitssolutions.com",
		"mylovefordogs1$",
	)

	// Send the email and return any error
	return dialer.DialAndSend(msg)
}
