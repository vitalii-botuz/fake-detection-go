package queries

const GetSiteTokenByUserID = `
	SELECT 1
	FROM site_tokens
	WHERE user_id = $1
`

const UpdateSiteToken = `
	UPDATE site_tokens
	SET token = $1
	WHERE user_id = $2
`

const SaveToken = `
		INSERT INTO site_tokens (
			user_id,
			token
		)
		VALUES ($1, $2)
		ON CONFLICT (user_id)
		DO UPDATE SET token = EXCLUDED.token
	`
