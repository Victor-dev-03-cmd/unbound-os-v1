module unbound.local/workspace

go 1.23.0

require unbound.local/auth v0.0.0

replace unbound.local/auth => ../auth

require unbound.local/runtime v0.0.0

replace unbound.local/runtime => ../runtime
