package queries

const GetChecks = `
	SELECT * FROM checks
`

const GetCheckByID = `
	SELECT * FROM checks WHERE id = $1
`

const GetChecksByUserID = `
	SELECT * FROM checks WHERE user_id = $1
`

const AddCheck = `
	INSERT INTO checks (
		user_id,
		user_input,
		check_result
	)
	VALUES ($1, $2, $3)
`

const RemoveCheck = `
	DELETE FROM checks WHERE id = $1
`

const UpdateCheck = `
	UPDATE checks
	SET
		user_input = COALESCE($1, user_input),
		check_result = COALESCE($2, check_result)
	WHERE id = $3
`
