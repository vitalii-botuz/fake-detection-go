package queries

const GetSubscriptions = `
	SELECT * FROM subscriptions
`

const GetSubscriptionByID = `
	SELECT * FROM subscriptions WHERE id = $1
`

const GetSubscriptionsByUserID = `
	SELECT * FROM subscriptions WHERE user_id = $1
`

const AddSubscription = `
	INSERT INTO subscriptions (
		user_id,
		start_date,
		end_date
	)
	VALUES ($1, $2, $3)
`

const UpdateSubscription = `
	UPDATE subscriptions
	SET
		start_date = COALESCE($2, start_date),
		end_date = COALESCE($3, end_date)
	WHERE id = $1
`

const DeleteSubscription = `
	DELETE FROM subscriptions WHERE id = $1
`
