// Package atproto is an atproto client: handle and DID resolution, OAuth (PAR, PKCE, DPoP) as a
// public native client, refresh, and XRPC record and blob calls (pressroom ADR 0016, ADR 0017 here).
//
// The client holds no state. A Session is a value the caller keeps (the shell stores its
// Credentials in Secrets); calls that refresh tokens or update the DPoP nonce return the updated
// Session. The loopback listener that receives the OAuth redirect belongs to the shell.
//
// Ported from Project DG (github.com/webxsid/pdg, internal/protocol/atproto),
// Copyright (c) 2026 webxsid, under the MIT License:
//
//	Permission is hereby granted, free of charge, to any person obtaining a
//	copy of this software and associated documentation files (the "Software"),
//	to deal in the Software without restriction, including without limitation
//	the rights to use, copy, modify, merge, publish, distribute, sublicense,
//	and/or sell copies of the Software, and to permit persons to whom the
//	Software is furnished to do so, subject to the following conditions: The
//	above copyright notice and this permission notice shall be included in all
//	copies or substantial portions of the Software. THE SOFTWARE IS PROVIDED
//	"AS IS", WITHOUT WARRANTY OF ANY KIND.
package atproto
