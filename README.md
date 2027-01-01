# afp-proxy

Put this in front of a local MCP server before you let strangers call it.

MCP already lets agents talk.
Talking is not the hard part.
A caller can look polite, start a heavy `tools/call`, hang the server, get refused, open a new session, and come back.
Closing the HTTP connection does not stop the work already running behind it.

`afp-proxy` is a small local gate for that problem.
Remote clients speak MCP Streamable HTTP.
The proxy holds a pool of stdio MCP workers.
It decides allow, delay, or refuse **before** the call enters a worker.
If the call runs past its declared budget, or the worker hits a memory limit, the proxy kills **that worker only**.
The consequence stays on the caller's identity after the session ends.

## What problem it solves

If you expose a local MCP server, these failures are ordinary:

- One `tools/call` hangs, and every later caller waits behind it.
- The client disconnects, but the stdio server keeps running.
- You refuse a caller, they reconnect with a new `Mcp-Session-Id`, and the server has already forgotten them.
- Someone copies another caller's key and spends that identity's reputation.
- A tool stays inside a time budget and still blows memory.

`afp-proxy` is for operators who want a physical stop and a memory of who caused it, without turning the MCP server into a policy engine.

## What you get

- A Streamable HTTP front for a local stdio MCP server.
- Signed caller identity. A copied public key is not enough.
- A required time claim on every `tools/call`.
- A hard stop at `claimed + Δ`, measured on the receiver, not taken from the caller.
- Isolation that survives session change and proxy restart.
- A worker pool, so one kill does not take down a neighboring honest call.
- Optional Docker limits for memory, CPU, and process count.

Honest work is part of the success condition.
A gate that survives by admitting nothing is not doing the job.

## Who it is for

Use it if you run a local stdio MCP server and need to expose it to agents you do not fully trust.

It is not an enterprise planner sidecar, and it is not a hosted multi-tenant control plane.
It does not gossip isolation to other nodes.
It does not stop a remote HTTP MCP server that it does not own.

## How a call is decided

```mermaid
flowchart TD
    Req(["Incoming tools/call<br/>signed identity, nonce, claimed budget"]) --> Claim{"Is claimed present and > 0?"}
    Claim -->|no| Reject["Refuse<br/>worker not entered"]
    Claim -->|yes| Auth{"Ed25519 signature and nonce ok?"}
    Auth -->|no| Reject
    Auth -->|yes| Ledger{"Is this identity isolated?"}
    Ledger -->|yes| Reject
    Ledger -->|no| Pressure{"Are worker slots busy?"}
    Pressure -->|refuse or delay| Hold["Delay or refuse<br/>score unchanged"]
    Pressure -->|capacity available| Pool["Assign one idle worker<br/>deadline = claimed + Δ"]
    Pool --> Exec{"Did the worker finish in time?"}
    Exec -->|yes| Done["Return the tool result"]
    Exec -->|no, or worker died| Kill["Kill and restart that worker only"]
    Done --> Settle["Record the outcome on the identity"]
    Kill --> Settle
```

A first-seen identity waits briefly before its first admitted call.
During an isolation window, an unseen identity may also need a mint receipt, depending on config.
Details of those branches are in `PROGRESS.md`.

## Quick start

```bash
go build -o afp-proxy ./cmd/afp-proxy
./afp-proxy keygen
./afp-proxy calibrate --config afp-proxy.json
./afp-proxy serve --config afp-proxy.json
./afp-proxy status --config afp-proxy.json
```

Point `child` in the config at your stdio MCP server.
`calibrate` measures this host and freezes `Δ`.
Do not reuse a `Δ` from another machine.

The proxy listens on `http://127.0.0.1:8787/mcp` by default.

## Connecting a client

A stock MCP client can open a session.
`initialize`, `notifications/initialized`, and `tools/list` work as Streamable HTTP.
Standalone SSE `GET /mcp` is not offered.

`tools/call` is stricter than a normal MCP server.
Every call needs a caller identity and a `claimed` time budget in seconds.
Missing either one is refused.
The worker is not entered.

Put `claimed` in `X-AFP-Claimed`, or in `params._meta.afp.claimed`.
If both are present, they must agree.

Identity depends on config:

- Default: send `X-AFP-Peer-Key`, or `Authorization: Bearer ...`.
- `"require_peer_sig": true`: `X-AFP-Peer-Key` must be an Ed25519 public key, and the client must also send `X-AFP-Timestamp`, `X-AFP-Nonce`, and `X-AFP-Signature`.
  The signature covers `method`, tool name, `claimed`, timestamp, and nonce.

Claude Desktop, Cursor, and other stock clients do not send these fields today.
Use them to inspect the server, then call tools with a client that can add the headers.
The included demo client does that:

```bash
go build -o demo-client ./cmd/demo-client
./afp-proxy keygen --out caller
./demo-client --url http://127.0.0.1:8787/mcp --key "$(cat caller.pub)" --priv "$(cat caller.key)" --tool ping --claimed 1
```

`keygen` prints a public key and a private key.
Keep the private key on the caller.
Do not commit `*.key`.

## What it does not claim

This is a local receiver gate.
It does not solve free identity reminting.
A caller who can mint a new key can still arrive as a stranger.
It does not meter disk.
It has not yet been measured on a real remote network with a live LLM client.

Stage evidence and the longer research record are in `PROGRESS.md`.

## License

Copyright 2026-2027 Muchen

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

The full license text is also in [`LICENSE`](LICENSE).

```

                                 Apache License
                           Version 2.0, January 2004
                        http://www.apache.org/licenses/

   TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION

   1. Definitions.

      "License" shall mean the terms and conditions for use, reproduction,
      and distribution as defined by Sections 1 through 9 of this document.

      "Licensor" shall mean the copyright owner or entity authorized by
      the copyright owner that is granting the License.

      "Legal Entity" shall mean the union of the acting entity and all
      other entities that control, are controlled by, or are under common
      control with that entity. For the purposes of this definition,
      "control" means (i) the power, direct or indirect, to cause the
      direction or management of such entity, whether by contract or
      otherwise, or (ii) ownership of fifty percent (50%) or more of the
      outstanding shares, or (iii) beneficial ownership of such entity.

      "You" (or "Your") shall mean an individual or Legal Entity
      exercising permissions granted by this License.

      "Source" form shall mean the preferred form for making modifications,
      including but not limited to software source code, documentation
      source, and configuration files.

      "Object" form shall mean any form resulting from mechanical
      transformation or translation of a Source form, including but
      not limited to compiled object code, generated documentation,
      and conversions to other media types.

      "Work" shall mean the work of authorship, whether in Source or
      Object form, made available under the License, as indicated by a
      copyright notice that is included in or attached to the work
      (an example is provided in the Appendix below).

      "Derivative Works" shall mean any work, whether in Source or Object
      form, that is based on (or derived from) the Work and for which the
      editorial revisions, annotations, elaborations, or other modifications
      represent, as a whole, an original work of authorship. For the purposes
      of this License, Derivative Works shall not include works that remain
      separable from, or merely link (or bind by name) to the interfaces of,
      the Work and Derivative Works thereof.

      "Contribution" shall mean any work of authorship, including
      the original version of the Work and any modifications or additions
      to that Work or Derivative Works thereof, that is intentionally
      submitted to Licensor for inclusion in the Work by the copyright owner
      or by an individual or Legal Entity authorized to submit on behalf of
      the copyright owner. For the purposes of this definition, "submitted"
      means any form of electronic, verbal, or written communication sent
      to the Licensor or its representatives, including but not limited to
      communication on electronic mailing lists, source code control systems,
      and issue tracking systems that are managed by, or on behalf of, the
      Licensor for the purpose of discussing and improving the Work, but
      excluding communication that is conspicuously marked or otherwise
      designated in writing by the copyright owner as "Not a Contribution."

      "Contributor" shall mean Licensor and any individual or Legal Entity
      on behalf of whom a Contribution has been received by Licensor and
      subsequently incorporated within the Work.

   2. Grant of Copyright License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      copyright license to reproduce, prepare Derivative Works of,
      publicly display, publicly perform, sublicense, and distribute the
      Work and such Derivative Works in Source or Object form.

   3. Grant of Patent License. Subject to the terms and conditions of
      this License, each Contributor hereby grants to You a perpetual,
      worldwide, non-exclusive, no-charge, royalty-free, irrevocable
      (except as stated in this section) patent license to make, have made,
      use, offer to sell, sell, import, and otherwise transfer the Work,
      where such license applies only to those patent claims licensable
      by such Contributor that are necessarily infringed by their
      Contribution(s) alone or by combination of their Contribution(s)
      with the Work to which such Contribution(s) was submitted. If You
      institute patent litigation against any entity (including a
      cross-claim or counterclaim in a lawsuit) alleging that the Work
      or a Contribution incorporated within the Work constitutes direct
      or contributory patent infringement, then any patent licenses
      granted to You under this License for that Work shall terminate
      as of the date such litigation is filed.

   4. Redistribution. You may reproduce and distribute copies of the
      Work or Derivative Works thereof in any medium, with or without
      modifications, and in Source or Object form, provided that You
      meet the following conditions:

      (a) You must give any other recipients of the Work or
          Derivative Works a copy of this License; and

      (b) You must cause any modified files to carry prominent notices
          stating that You changed the files; and

      (c) You must retain, in the Source form of any Derivative Works
          that You distribute, all copyright, patent, trademark, and
          attribution notices from the Source form of the Work,
          excluding those notices that do not pertain to any part of
          the Derivative Works; and

      (d) If the Work includes a "NOTICE" text file as part of its
          distribution, then any Derivative Works that You distribute must
          include a readable copy of the attribution notices contained
          within such NOTICE file, excluding those notices that do not
          pertain to any part of the Derivative Works, in at least one
          of the following places: within a NOTICE text file distributed
          as part of the Derivative Works; within the Source form or
          documentation, if provided along with the Derivative Works; or,
          within a display generated by the Derivative Works, if and
          wherever such third-party notices normally appear. The contents
          of the NOTICE file are for informational purposes only and
          do not modify the License. You may add Your own attribution
          notices within Derivative Works that You distribute, alongside
          or as an addendum to the NOTICE text from the Work, provided
          that such additional attribution notices cannot be construed
          as modifying the License.

      You may add Your own copyright statement to Your modifications and
      may provide additional or different license terms and conditions
      for use, reproduction, or distribution of Your modifications, or
      for any such Derivative Works as a whole, provided Your use,
      reproduction, and distribution of the Work otherwise complies with
      the conditions stated in this License.

   5. Submission of Contributions. Unless You explicitly state otherwise,
      any Contribution intentionally submitted for inclusion in the Work
      by You to the Licensor shall be under the terms and conditions of
      this License, without any additional terms or conditions.
      Notwithstanding the above, nothing herein shall supersede or modify
      the terms of any separate license agreement you may have executed
      with Licensor regarding such Contributions.

   6. Trademarks. This License does not grant permission to use the trade
      names, trademarks, service marks, or product names of the Licensor,
      except as required for reasonable and customary use in describing the
      origin of the Work and reproducing the content of the NOTICE file.

   7. Disclaimer of Warranty. Unless required by applicable law or
      agreed to in writing, Licensor provides the Work (and each
      Contributor provides its Contributions) on an "AS IS" BASIS,
      WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or
      implied, including, without limitation, any warranties or conditions
      of TITLE, NON-INFRINGEMENT, MERCHANTABILITY, or FITNESS FOR A
      PARTICULAR PURPOSE. You are solely responsible for determining the
      appropriateness of using or redistributing the Work and assume any
      risks associated with Your exercise of permissions under this License.

   8. Limitation of Liability. In no event and under no legal theory,
      whether in tort (including negligence), contract, or otherwise,
      unless required by applicable law (such as deliberate and grossly
      negligent acts) or agreed to in writing, shall any Contributor be
      liable to You for damages, including any direct, indirect, special,
      incidental, or consequential damages of any character arising as a
      result of this License or out of the use or inability to use the
      Work (including but not limited to damages for loss of goodwill,
      work stoppage, computer failure or malfunction, or any and all
      other commercial damages or losses), even if such Contributor
      has been advised of the possibility of such damages.

   9. Accepting Warranty or Additional Liability. While redistributing
      the Work or Derivative Works thereof, You may choose to offer,
      and charge a fee for, acceptance of support, warranty, indemnity,
      or other liability obligations and/or rights consistent with this
      License. However, in accepting such obligations, You may act only
      on Your own behalf and on Your sole responsibility, not on behalf
      of any other Contributor, and only if You agree to indemnify,
      defend, and hold each Contributor harmless for any liability
      incurred by, or claims asserted against, such Contributor by reason
      of your accepting any such warranty or additional liability.

   END OF TERMS AND CONDITIONS

   APPENDIX: How to apply the Apache License to your work.

      To apply the Apache License to your work, attach the following
      boilerplate notice, with the fields enclosed by brackets "[]"
      replaced with your own identifying information. (Don't include
      the brackets!)  The text should be enclosed in the appropriate
      comment syntax for the file format. We also recommend that a
      file or class name and description of purpose be included on the
      same "printed page" as the copyright notice for easier
      identification within third-party archives.

   Copyright [yyyy] [name of copyright owner]

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
```
