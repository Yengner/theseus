Scenario	Today	
Rolled-back page calls an API that changed	Breaks, and Theseus sees a 200	
Form on a rolled-back page	Works	
Form in a tab opened before the rollback	Fails with 409	
Form or API call in a tab still open when you ship	Fails	
Clicking from a v42 page to a v41 page	Works, with a full reload	

The first row is the worst: the button does nothing, and Theseus never finds out.

I didn't test requests that come from outside your app:

Caller	What to do
OAuth callback	v41 may start a login that v42 finishes, so keep the login data readable by both
Webhooks	Save each event's ID so repeats are ignored. Return an error if it fails, so the sender tries again (Stripe retries for up to 3 days)
Scheduled jobs	Run them on one version only, never both
Database	Add the new shape, move everything over, then remove the old one