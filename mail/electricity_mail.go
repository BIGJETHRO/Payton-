package mail

import (
	gomail "gopkg.in/gomail.v2"
)

func ElectricityMail(name, amount, meterNumber, tokenCode, units, email string) error {
	body := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Electricity Token Purchase</title>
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
            background: #007bff;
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
        .token {
            font-size: 20px;
            font-weight: bold;
            color: #dc3545;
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
            Electricity Token Purchase
        </div>
        <div class="content">
            <p>Dear ` + name + `,</p>
            <p>Your electricity token purchase was successful. Below are your details:</p>
            
            <div class="details">
                <p><strong>Amount Paid:</strong> <span class="amount">` + amount + `</span></p>
                <p><strong>Meter Number:</strong> ` + meterNumber + `</p>
                <p><strong>Token Code:</strong> <span class="token">` + tokenCode + `</span></p>
                <p><strong>Units Purchased:</strong> ` + units + ` kWh</p>
                <p><strong>Status:</strong> Successful</p>
            </div>
            
            <p>Please enter the token code into your prepaid meter to activate your electricity.</p>
            
            <p>Thank you for using our services. If you have any questions, please contact our support team.</p>
            
            <p>Best regards,<br>Your Service Provider</p>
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
	msg.SetHeader("Subject", "Your Electricity Token Purchase")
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
