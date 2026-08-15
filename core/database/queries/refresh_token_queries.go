package queries

const CreateRefreshToken = `
	INSERT INTO refresh_tokens (
		user_id,
		token_hash,
		family_id,
		expires_at
	)
	VALUES ($1, $2, $3, $4)
`

const GetRefreshTokenByHash = `
	SELECT
		id,
		user_id,
		token_hash,
		family_id,
		expires_at,
		created_at,
		revoked_at
	FROM refresh_tokens
	WHERE token_hash = $1
`

const RevokeRefreshToken = `
	UPDATE refresh_tokens
	SET revoked_at = NOW()
	WHERE id = $1
`

const RevokeRefreshTokenFamily = `
	UPDATE refresh_tokens
	SET revoked_at = NOW()
	WHERE family_id = $1
	AND revoked_at IS NULL
`

const DeleteExpiredRefreshTokens = `
	DELETE FROM refresh_tokens
	WHERE expires_at < NOW()
`
