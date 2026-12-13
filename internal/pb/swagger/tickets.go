package swagger

import _ "embed"

//go:embed ticket_api/tickets.swagger.json
var TicketSpec []byte
