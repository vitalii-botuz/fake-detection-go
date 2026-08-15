package queries

const GetTransactions = `
	SELECT * FROM transactions
`

const GetTransactionByID = `
	SELECT * FROM transactions WHERE id = $1
`

const GetTransactionsByUserID = `
	SELECT * FROM transactions WHERE user_id = $1
`

const AddTransaction = `
	INSERT INTO transactions (
		user_id,
		order_id,
		amount,
		currency,
		status,
		description,
		card
	)
	VALUES ($1, $2, $3, $4, $5, $6, $7)
`

const UpdateTransaction = `
	UPDATE transactions
	SET
		order_id = COALESCE($2, order_id),
		amount = COALESCE($3, amount),
		currency = COALESCE($4, currency),
		status = COALESCE($5, status),
		description = COALESCE($6, description),
		card = COALESCE($7, card)
	WHERE id = $1
`

const DeleteTransaction = `
	DELETE FROM transactions WHERE id = $1
`

const GetLastOrderID = `
	SELECT order_id
	FROM transactions
	ORDER BY id DESC
	LIMIT 1
`
