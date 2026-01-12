# Security

- The dashboard and API listen on 127.0.0.1 by default. To listen wider, a password is required.
- Neither speaks HTTPS. Put a reverse proxy with TLS in front before using them over a network,
  and limit login attempts there: Kaamdar does not.
- There is one password and one token, with full access. There are no user accounts.
- Payloads, step results and errors are stored as they are and shown on the dashboard. Do not put
  secrets or card numbers in them; store a reference instead.
- Changing actions from the browser are refused when they come from another site.
- Anyone who can write to the database can add jobs. Give the database its own user and password.
