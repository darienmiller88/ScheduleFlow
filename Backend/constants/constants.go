package constants

const (

	// Query to add a new specialist to the database
	AddSpecialist        string = `INSERT INTO specialists (first_name, last_name, email, password_hash, name_abbrev, specialty, phone_number) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`

	// Query to add a new email verification entry to the database for a specialist
	AddEmailVerification string = `INSERT INTO email_verification (specialist_id, code_hash, expires_at) VALUES ($1, $2, $3) RETURNING id`

	// Query to add a new sent email entry to the database for a specialist
	AddSentEmail string = `INSERT INTO sent_emails (file_path, specialist_id) VALUES ($1, $2) RETURNING id`

	// Query to add a new schedule entry to the database for a specialist
	AddSchedule string = `INSERT INTO schedules (specialist_id, file_path, send_date) VALUES ($1, $2, $3) RETURNING id`
	
	// Query to retrieve an email verification entry from the database by specialist ID
	GetEmailVerification string = `SELECT * FROM email_verification WHERE specialist_id = $1`

	// Query to retrieve a specialist's password from the database by their email
	GetPasswordByEmail   string = `SELECT password FROM specialists WHERE email = $1`

	// Query to retrieve a specialist from the database by their email
	GetSpecialistByEmail string = `SELECT * FROM specialists WHERE email = $1`

	// Query to retrieve an email verification entry from the database by specialist email
	GetEmailVerificationByEmail string = `SELECT * FROM email_verification WHERE specialist_id = (SELECT id FROM specialists WHERE email = $1)`

	// Query to retrieve a specialist from the database by their ID
	GetSpecialistById    string = `SELECT * FROM specialists WHERE id = $1`

	// Query to retrieve all sent email entries for a given specialist ID
	GetSentEmailBySpecialistId string = `SELECT * FROM sent_emails WHERE specialist_id = $1`

	// Query to retrieve all sent email entries in the database by specialist ID
	GetAllSentEmailsBySpecialistId string = `SELECT * FROM sent_emails WHERE specialist_id = $1`

	// Query to retrieve all schedule entries for a given specialist ID
	GetScheduleBySpecialistId string = `SELECT * FROM schedules WHERE specialist_id = $1`

	//Query to retreive all schedules
	GetAllSchedules string = `SELECT * FROM schedules`

	//Query to retrieve all supervisor emails
	GetSupervisorEmails string = `SELECT email FROM supervisors`

	//Query to retireve all specialists
	GetSpecialists string = `SELECT * FROM specialists`


	// Query to update a specialist's information in the database by their ID
	UpdateSpecialist     string = `
		UPDATE specialists 
		SET 
			updated_at = NOW(),
			first_name = $1, 
			last_name = $2,
			email = $3, 
			password_hash = $4 
		WHERE 
			id = $5
	`

	// Query to update an email verification entry in the database by specialist ID
	UpdateEmailVerification string = `
		UPDATE email_verification 
		SET
			updated_at = NOW(),
			code_hash = $1,
			expires_at = $2
		WHERE
			specialist_id = $3
	`

	// Query to delete a specialist from the database by their ID if they choose to close their account.
	DeleteSpecialist        string = `DELETE FROM specialists WHERE id = $1`

	// Query to delete an email verification entry from the database by specialist ID
	DeleteEmailVerification string = `DELETE FROM email_verification WHERE specialist_id = $1`

	//Query to delete a schedule for a specialist, preventing it from being sent.
	DeleteSchedule          string = `DELETE FROM schedules WHERE specialist_id = $1`
)