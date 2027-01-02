# Screenshots of the UI mockups

These are pictures of the mockups for the minidns web UI ([RFC 0009](../../rfc/0009-ui-design.md)), one for each screen and each state of a screen: 169 in all. They are here so that the design can be read on GitHub without opening anything else. Click a picture to see it in full size.

The mockups themselves are in [`../0009/`](../0009/). Open [`../0009/index.html`](../0009/index.html) in a browser to see them; they work offline. Under each picture is the name of the mockup it was taken from, as a link to that file in `../0009/mockups/`. A picture is named like its mockup: `light/lookup.png` shows `light-lookup.dc.html`. The wireframes are not pictured here.

- `light/` and `dark/`: screens 1280 px wide in the two themes. Every page is drawn in both; the states of a page are drawn in light only.
- `phone/`: screens 390 px wide.

All names and addresses are examples (`example.com`, `192.0.2.0/24`, `2001:db8::/32`). The pictures are made from the mockups; when a mockup changes, its picture must be made again.

## Contents

- [Dashboard](#dashboard)
- [Query log](#query-log)
- [Lookup](#lookup)
- [Local DNS](#local-dns)
- [Client groups](#client-groups)
- [Upstreams](#upstreams)
- [Blocklists](#blocklists)
- [Allowed and blocked](#allowed-and-blocked)
- [Cluster](#cluster)
- [Health](#health)
- [Settings and users](#settings-and-users)
- [First-run setup](#first-run-setup)
- [Menus and top bar](#menus-and-top-bar)
- [Shared parts](#shared-parts)

## Dashboard

The first page after signing in: it shows what the last day looked like. The top bar says what needs attention, on every page. One button pauses ad blocking, and its drawer shows what was blocked for this device.

<table>
<tr><td valign="top" width="416"><a href="light/dashboard.png"><img src="light/dashboard.png" width="400" alt="Dashboard with one node not answering, light"></a><br><sub>Dashboard with one node not answering, light · <a href="../0009/mockups/light-dashboard.dc.html"><code>light-dashboard</code></a></sub></td><td valign="top" width="416"><a href="dark/dashboard.png"><img src="dark/dashboard.png" width="400" alt="Dashboard with one node not answering, dark"></a><br><sub>Dashboard with one node not answering, dark · <a href="../0009/mockups/dark-dashboard.dc.html"><code>dark-dashboard</code></a></sub></td></tr>
</table>

States:

<table>
<tr><td valign="top" width="274"><a href="light/dashboard-fine.png"><img src="light/dashboard-fine.png" width="258" alt="Everything is working"></a><br><sub>Everything is working · <a href="../0009/mockups/light-dashboard-fine.dc.html"><code>light-dashboard-fine</code></a></sub></td><td valign="top" width="274"><a href="light/dashboard-pause.png"><img src="light/dashboard-pause.png" width="258" alt="Pausing ad blocking"></a><br><sub>Pausing ad blocking · <a href="../0009/mockups/light-dashboard-pause.dc.html"><code>light-dashboard-pause</code></a></sub></td><td valign="top" width="274"><a href="light/dashboard-paused.png"><img src="light/dashboard-paused.png" width="258" alt="Blocking is paused"></a><br><sub>Blocking is paused · <a href="../0009/mockups/light-dashboard-paused.dc.html"><code>light-dashboard-paused</code></a></sub></td></tr>
<tr><td valign="top" width="274"><a href="light/dashboard-fresh.png"><img src="light/dashboard-fresh.png" width="258" alt="A new server with no queries yet"></a><br><sub>A new server with no queries yet · <a href="../0009/mockups/light-dashboard-fresh.dc.html"><code>light-dashboard-fresh</code></a></sub></td><td valign="top" width="274"><a href="light/dashboard-why.png"><img src="light/dashboard-why.png" width="258" alt="The “Why?” drawer for a blocked name"></a><br><sub>The “Why?” drawer for a blocked name · <a href="../0009/mockups/light-dashboard-why.dc.html"><code>light-dashboard-why</code></a></sub></td><td valign="top" width="274"><a href="light/dashboard-chart-read.png"><img src="light/dashboard-chart-read.png" width="258" alt="The chart read as a table"></a><br><sub>The chart read as a table · <a href="../0009/mockups/light-dashboard-chart-read.dc.html"><code>light-dashboard-chart-read</code></a></sub></td></tr>
</table>

<details>
<summary>Open: Specification sheet: sizes, colours and rules of the dashboard (a tall image)</summary>
<br>

<table>
<tr><td valign="top" width="274"><a href="light/dashboard-specification.png"><img src="light/dashboard-specification.png" width="258" alt="Specification sheet: sizes, colours and rules of the dashboard"></a><br><sub>Specification sheet: sizes, colours and rules of the dashboard · <a href="../0009/mockups/light-dashboard-specification.dc.html"><code>light-dashboard-specification</code></a></sub></td></tr>
</table>

</details>

On a phone:

<details>
<summary>Open: Dashboard, light (a tall image)</summary>
<br>

<table>
<tr><td valign="top" width="236"><a href="phone/light-dashboard-phone.png"><img src="phone/light-dashboard-phone.png" width="220" alt="Dashboard, light, on a phone"></a><br><sub>Dashboard, light · <a href="../0009/mockups/light-dashboard-phone.dc.html"><code>light-dashboard-phone</code></a></sub></td></tr>
</table>

</details>

<details>
<summary>Open: Dashboard, dark (a tall image)</summary>
<br>

<table>
<tr><td valign="top" width="236"><a href="phone/dark-dashboard-phone.png"><img src="phone/dark-dashboard-phone.png" width="220" alt="Dashboard, dark, on a phone"></a><br><sub>Dashboard, dark · <a href="../0009/mockups/dark-dashboard-phone.dc.html"><code>dark-dashboard-phone</code></a></sub></td></tr>
</table>

</details>

## Query log

Every name a device asked for and what minidns answered, with a “Why?” for each row.

<table>
<tr><td valign="top" width="416"><a href="light/query-log.png"><img src="light/query-log.png" width="400" alt="Query log with new queries arriving, light"></a><br><sub>Query log with new queries arriving, light · <a href="../0009/mockups/light-query-log.dc.html"><code>light-query-log</code></a></sub></td><td valign="top" width="416"><a href="dark/query-log.png"><img src="dark/query-log.png" width="400" alt="Query log with new queries arriving, dark"></a><br><sub>Query log with new queries arriving, dark · <a href="../0009/mockups/dark-query-log.dc.html"><code>dark-query-log</code></a></sub></td></tr>
</table>

States:

<table>
<tr><td valign="top" width="416"><a href="light/query-log-why.png"><img src="light/query-log-why.png" width="400" alt="“Why?” for a blocked query, with the form to allow the name"></a><br><sub>“Why?” for a blocked query, with the form to allow the name · <a href="../0009/mockups/light-query-log-why.dc.html"><code>light-query-log-why</code></a></sub></td><td valign="top" width="416"><a href="light/query-log-allowed.png"><img src="light/query-log-allowed.png" width="400" alt="The same drawer after the name was allowed"></a><br><sub>The same drawer after the name was allowed · <a href="../0009/mockups/light-query-log-allowed.dc.html"><code>light-query-log-allowed</code></a></sub></td></tr>
<tr><td valign="top" width="416"><a href="light/query-log-none.png"><img src="light/query-log-none.png" width="400" alt="Filters that match nothing"></a><br><sub>Filters that match nothing · <a href="../0009/mockups/light-query-log-none.dc.html"><code>light-query-log-none</code></a></sub></td><td valign="top" width="416"><a href="light/query-log-empty.png"><img src="light/query-log-empty.png" width="400" alt="No queries yet"></a><br><sub>No queries yet · <a href="../0009/mockups/light-query-log-empty.dc.html"><code>light-query-log-empty</code></a></sub></td></tr>
</table>

On a phone:

<table>
<tr><td valign="top" width="176"><a href="phone/light-query-log-phone.png"><img src="phone/light-query-log-phone.png" width="160" alt="Query log, light, on a phone"></a><br><sub>Query log, light · <a href="../0009/mockups/light-query-log-phone.dc.html"><code>light-query-log-phone</code></a></sub></td><td valign="top" width="176"><a href="phone/light-query-log-why-phone.png"><img src="phone/light-query-log-why-phone.png" width="160" alt="“Why?” as a full screen, on a phone"></a><br><sub>“Why?” as a full screen · <a href="../0009/mockups/light-query-log-why-phone.dc.html"><code>light-query-log-why-phone</code></a></sub></td><td valign="top" width="176"><a href="phone/dark-query-log-phone.png"><img src="phone/dark-query-log-phone.png" width="160" alt="Query log, dark, on a phone"></a><br><sub>Query log, dark · <a href="../0009/mockups/dark-query-log-phone.dc.html"><code>dark-query-log-phone</code></a></sub></td></tr>
</table>

## Lookup

Answers “what would this device get for this name, and why?” without waiting for the device to ask.

<table>
<tr><td valign="top" width="416"><a href="light/lookup.png"><img src="light/lookup.png" width="400" alt="Lookup of a local name that differs by client group, light"></a><br><sub>Lookup of a local name that differs by client group, light · <a href="../0009/mockups/light-lookup.dc.html"><code>light-lookup</code></a></sub></td><td valign="top" width="416"><a href="dark/lookup.png"><img src="dark/lookup.png" width="400" alt="Lookup of a local name that differs by client group, dark"></a><br><sub>Lookup of a local name that differs by client group, dark · <a href="../0009/mockups/dark-lookup.dc.html"><code>dark-lookup</code></a></sub></td></tr>
</table>

States:

<table>
<tr><td valign="top" width="416"><a href="light/lookup-blocked.png"><img src="light/lookup-blocked.png" width="400" alt="A name that a blocklist blocks, with the form to allow it"></a><br><sub>A name that a blocklist blocks, with the form to allow it · <a href="../0009/mockups/light-lookup-blocked.dc.html"><code>light-lookup-blocked</code></a></sub></td><td valign="top" width="416"><a href="light/lookup-upstream.png"><img src="light/lookup-upstream.png" width="400" alt="A name answered by an upstream resolver"></a><br><sub>A name answered by an upstream resolver · <a href="../0009/mockups/light-lookup-upstream.dc.html"><code>light-lookup-upstream</code></a></sub></td></tr>
</table>

On a phone:

<table>
<tr><td valign="top" width="176"><a href="phone/light-lookup-phone.png"><img src="phone/light-lookup-phone.png" width="160" alt="Lookup, light, on a phone"></a><br><sub>Lookup, light · <a href="../0009/mockups/light-lookup-phone.dc.html"><code>light-lookup-phone</code></a></sub></td><td valign="top" width="176"><a href="phone/dark-lookup-phone.png"><img src="phone/dark-lookup-phone.png" width="160" alt="Lookup, dark, on a phone"></a><br><sub>Lookup, dark · <a href="../0009/mockups/dark-lookup-phone.dc.html"><code>dark-lookup-phone</code></a></sub></td></tr>
</table>

## Local DNS

The names minidns answers itself, grouped into zones. A name can give different answers to different client groups.

### Zones

<table>
<tr><td valign="top" width="416"><a href="light/zones.png"><img src="light/zones.png" width="400" alt="List of zones, light"></a><br><sub>List of zones, light · <a href="../0009/mockups/light-zones.dc.html"><code>light-zones</code></a></sub></td><td valign="top" width="416"><a href="dark/zones.png"><img src="dark/zones.png" width="400" alt="List of zones, dark"></a><br><sub>List of zones, dark · <a href="../0009/mockups/dark-zones.dc.html"><code>dark-zones</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/zone-add.png"><img src="light/zone-add.png" width="400" alt="Add a zone, light"></a><br><sub>Add a zone, light · <a href="../0009/mockups/light-zone-add.dc.html"><code>light-zone-add</code></a></sub></td><td valign="top" width="416"><a href="dark/zone-add.png"><img src="dark/zone-add.png" width="400" alt="Add a zone, dark"></a><br><sub>Add a zone, dark · <a href="../0009/mockups/dark-zone-add.dc.html"><code>dark-zone-add</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/zone.png"><img src="light/zone.png" width="400" alt="One zone and its names, light"></a><br><sub>One zone and its names, light · <a href="../0009/mockups/light-zone.dc.html"><code>light-zone</code></a></sub></td><td valign="top" width="416"><a href="dark/zone.png"><img src="dark/zone.png" width="400" alt="One zone and its names, dark"></a><br><sub>One zone and its names, dark · <a href="../0009/mockups/dark-zone.dc.html"><code>dark-zone</code></a></sub></td></tr>
</table>

States:

<table>
<tr><td valign="top" width="416"><a href="light/zones-empty.png"><img src="light/zones-empty.png" width="400" alt="No zone yet"></a><br><sub>No zone yet · <a href="../0009/mockups/light-zones-empty.dc.html"><code>light-zones-empty</code></a></sub></td><td valign="top" width="416"><a href="light/zone-add-public.png"><img src="light/zone-add-public.png" width="400" alt="Adding a zone that also exists on the internet"></a><br><sub>Adding a zone that also exists on the internet · <a href="../0009/mockups/light-zone-add-public.dc.html"><code>light-zone-add-public</code></a></sub></td></tr>
<tr><td valign="top" width="416"><a href="light/zone-settings.png"><img src="light/zone-settings.png" width="400" alt="Settings of a zone"></a><br><sub>Settings of a zone · <a href="../0009/mockups/light-zone-settings.dc.html"><code>light-zone-settings</code></a></sub></td><td valign="top" width="416"><a href="light/zone-delete.png"><img src="light/zone-delete.png" width="400" alt="Deleting a zone"></a><br><sub>Deleting a zone · <a href="../0009/mockups/light-zone-delete.dc.html"><code>light-zone-delete</code></a></sub></td></tr>
</table>

### Record editor

One name and its answers, in a wide drawer over the names of the zone. The simple form covers one answer for everyone; the list of answers appears when clients should get different ones.

<table>
<tr><td valign="top" width="416"><a href="light/record-simple.png"><img src="light/record-simple.png" width="400" alt="Add a name with one answer, light"></a><br><sub>Add a name with one answer, light · <a href="../0009/mockups/light-record-simple.dc.html"><code>light-record-simple</code></a></sub></td><td valign="top" width="416"><a href="dark/record-simple.png"><img src="dark/record-simple.png" width="400" alt="Add a name with one answer, dark"></a><br><sub>Add a name with one answer, dark · <a href="../0009/mockups/dark-record-simple.dc.html"><code>dark-record-simple</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/record-simple-advanced.png"><img src="light/record-simple-advanced.png" width="400" alt="The simple form with “Advanced” open"></a><br><sub>The simple form with “Advanced” open · <a href="../0009/mockups/light-record-simple-advanced.dc.html"><code>light-record-simple-advanced</code></a></sub></td><td valign="top" width="416"><a href="light/record-simple-error.png"><img src="light/record-simple-error.png" width="400" alt="An address that is not valid"></a><br><sub>An address that is not valid · <a href="../0009/mockups/light-record-simple-error.dc.html"><code>light-record-simple-error</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/record-answers.png"><img src="light/record-answers.png" width="400" alt="A name with several answers, read from the top, light"></a><br><sub>A name with several answers, read from the top, light · <a href="../0009/mockups/light-record-answers.dc.html"><code>light-record-answers</code></a></sub></td><td valign="top" width="416"><a href="dark/record-answers.png"><img src="dark/record-answers.png" width="400" alt="A name with several answers, read from the top, dark"></a><br><sub>A name with several answers, read from the top, dark · <a href="../0009/mockups/dark-record-answers.dc.html"><code>dark-record-answers</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/record-answers-try.png"><img src="light/record-answers-try.png" width="400" alt="“Try it” open: what each client gets"></a><br><sub>“Try it” open: what each client gets · <a href="../0009/mockups/light-record-answers-try.dc.html"><code>light-record-answers-try</code></a></sub></td><td valign="top" width="416"><a href="light/record-answers-edit.png"><img src="light/record-answers-edit.png" width="400" alt="One answer open for editing"></a><br><sub>One answer open for editing · <a href="../0009/mockups/light-record-answers-edit.dc.html"><code>light-record-answers-edit</code></a></sub></td></tr>
<tr><td valign="top" width="416"><a href="light/record-answers-warning.png"><img src="light/record-answers-warning.png" width="400" alt="An answer that can never be reached"></a><br><sub>An answer that can never be reached · <a href="../0009/mockups/light-record-answers-warning.dc.html"><code>light-record-answers-warning</code></a></sub></td><td valign="top" width="416"><a href="light/record-answers-conflict.png"><img src="light/record-answers-conflict.png" width="400" alt="Someone else saved the name meanwhile"></a><br><sub>Someone else saved the name meanwhile · <a href="../0009/mockups/light-record-answers-conflict.dc.html"><code>light-record-answers-conflict</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/record-helpers.png"><img src="light/record-helpers.png" width="400" alt="Choosing the clients of an answer, light"></a><br><sub>Choosing the clients of an answer, light · <a href="../0009/mockups/light-record-helpers.dc.html"><code>light-record-helpers</code></a></sub></td><td valign="top" width="416"><a href="dark/record-helpers.png"><img src="dark/record-helpers.png" width="400" alt="Choosing the clients of an answer, dark"></a><br><sub>Choosing the clients of an answer, dark · <a href="../0009/mockups/dark-record-helpers.dc.html"><code>dark-record-helpers</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="274"><a href="light/record-helpers-cidr.png"><img src="light/record-helpers-cidr.png" width="258" alt="Typing a range of addresses"></a><br><sub>Typing a range of addresses · <a href="../0009/mockups/light-record-helpers-cidr.dc.html"><code>light-record-helpers-cidr</code></a></sub></td><td valign="top" width="274"><a href="light/record-helpers-new-group.png"><img src="light/record-helpers-new-group.png" width="258" alt="Making a new group on the way"></a><br><sub>Making a new group on the way · <a href="../0009/mockups/light-record-helpers-new-group.dc.html"><code>light-record-helpers-new-group</code></a></sub></td><td valign="top" width="274"><a href="light/record-helpers-router.png"><img src="light/record-helpers-router.png" width="258" alt="A device known by the name its router gave it"></a><br><sub>A device known by the name its router gave it · <a href="../0009/mockups/light-record-helpers-router.dc.html"><code>light-record-helpers-router</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/record-public.png"><img src="light/record-public.png" width="400" alt="A name where one group gets the public answer, light"></a><br><sub>A name where one group gets the public answer, light · <a href="../0009/mockups/light-record-public.dc.html"><code>light-record-public</code></a></sub></td><td valign="top" width="416"><a href="dark/record-public.png"><img src="dark/record-public.png" width="400" alt="A name where one group gets the public answer, dark"></a><br><sub>A name where one group gets the public answer, dark · <a href="../0009/mockups/dark-record-public.dc.html"><code>dark-record-public</code></a></sub></td></tr>
</table>

On a phone:

<table>
<tr><td valign="top" width="176"><a href="phone/light-record-phone-list.png"><img src="phone/light-record-phone-list.png" width="160" alt="The answers as a list, on a phone"></a><br><sub>The answers as a list · <a href="../0009/mockups/light-record-phone-list.dc.html"><code>light-record-phone-list</code></a></sub></td><td valign="top" width="176"><a href="phone/light-record-phone.png"><img src="phone/light-record-phone.png" width="160" alt="One answer open, on a phone"></a><br><sub>One answer open · <a href="../0009/mockups/light-record-phone.dc.html"><code>light-record-phone</code></a></sub></td><td valign="top" width="176"><a href="phone/dark-record-phone.png"><img src="phone/dark-record-phone.png" width="160" alt="One answer open, dark, on a phone"></a><br><sub>One answer open, dark · <a href="../0009/mockups/dark-record-phone.dc.html"><code>dark-record-phone</code></a></sub></td></tr>
</table>

## Client groups

Named sets of devices, for when some of them should get different answers, blocking or upstream resolvers.

<table>
<tr><td valign="top" width="416"><a href="light/client-groups.png"><img src="light/client-groups.png" width="400" alt="Client groups, and devices in no group, light"></a><br><sub>Client groups, and devices in no group, light · <a href="../0009/mockups/light-client-groups.dc.html"><code>light-client-groups</code></a></sub></td><td valign="top" width="416"><a href="dark/client-groups.png"><img src="dark/client-groups.png" width="400" alt="Client groups, and devices in no group, dark"></a><br><sub>Client groups, and devices in no group, dark · <a href="../0009/mockups/dark-client-groups.dc.html"><code>dark-client-groups</code></a></sub></td></tr>
</table>

States:

<table>
<tr><td valign="top" width="274"><a href="light/client-groups-group.png"><img src="light/client-groups-group.png" width="258" alt="Editing a group"></a><br><sub>Editing a group · <a href="../0009/mockups/light-client-groups-group.dc.html"><code>light-client-groups-group</code></a></sub></td><td valign="top" width="274"><a href="light/client-groups-in-use.png"><img src="light/client-groups-in-use.png" width="258" alt="Deleting a group that is in use, with its rules or by moving them"></a><br><sub>Deleting a group that is in use, with its rules or by moving them · <a href="../0009/mockups/light-client-groups-in-use.dc.html"><code>light-client-groups-in-use</code></a></sub></td><td valign="top" width="274"><a href="light/client-groups-empty.png"><img src="light/client-groups-empty.png" width="258" alt="No group yet"></a><br><sub>No group yet · <a href="../0009/mockups/light-client-groups-empty.dc.html"><code>light-client-groups-empty</code></a></sub></td></tr>
</table>

## Upstreams

The resolvers minidns asks when it does not know a name itself, and the rules that send some names or clients to other resolvers.

### Resolvers

<table>
<tr><td valign="top" width="416"><a href="light/upstreams.png"><img src="light/upstreams.png" width="400" alt="Resolvers in their groups, light"></a><br><sub>Resolvers in their groups, light · <a href="../0009/mockups/light-upstreams.dc.html"><code>light-upstreams</code></a></sub></td><td valign="top" width="416"><a href="dark/upstreams.png"><img src="dark/upstreams.png" width="400" alt="Resolvers in their groups, dark"></a><br><sub>Resolvers in their groups, dark · <a href="../0009/mockups/dark-upstreams.dc.html"><code>dark-upstreams</code></a></sub></td></tr>
</table>

States:

<table>
<tr><td valign="top" width="416"><a href="light/upstreams-node.png"><img src="light/upstreams-node.png" width="400" alt="One node cannot reach a resolver"></a><br><sub>One node cannot reach a resolver · <a href="../0009/mockups/light-upstreams-node.dc.html"><code>light-upstreams-node</code></a></sub></td><td valign="top" width="416"><a href="light/upstreams-single.png"><img src="light/upstreams-single.png" width="400" alt="Only the default group"></a><br><sub>Only the default group · <a href="../0009/mockups/light-upstreams-single.dc.html"><code>light-upstreams-single</code></a></sub></td></tr>
<tr><td valign="top" width="416"><a href="light/upstreams-server.png"><img src="light/upstreams-server.png" width="400" alt="Editing a resolver, with what each node sees"></a><br><sub>Editing a resolver, with what each node sees · <a href="../0009/mockups/light-upstreams-server.dc.html"><code>light-upstreams-server</code></a></sub></td><td valign="top" width="416"><a href="light/upstreams-check-failed.png"><img src="light/upstreams-check-failed.png" width="400" alt="Not saved: the new resolver did not answer"></a><br><sub>Not saved: the new resolver did not answer · <a href="../0009/mockups/light-upstreams-check-failed.dc.html"><code>light-upstreams-check-failed</code></a></sub></td></tr>
</table>

### Routing rules

<table>
<tr><td valign="top" width="416"><a href="light/routing-rules.png"><img src="light/routing-rules.png" width="400" alt="Routing rules, light"></a><br><sub>Routing rules, light · <a href="../0009/mockups/light-routing-rules.dc.html"><code>light-routing-rules</code></a></sub></td><td valign="top" width="416"><a href="dark/routing-rules.png"><img src="dark/routing-rules.png" width="400" alt="Routing rules, dark"></a><br><sub>Routing rules, dark · <a href="../0009/mockups/dark-routing-rules.dc.html"><code>dark-routing-rules</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/routing-rules-rule.png"><img src="light/routing-rules-rule.png" width="400" alt="One rule opened"></a><br><sub>One rule opened · <a href="../0009/mockups/light-routing-rules-rule.dc.html"><code>light-routing-rules-rule</code></a></sub></td><td valign="top" width="416"><a href="light/routing-rules-empty.png"><img src="light/routing-rules-empty.png" width="400" alt="No rule yet"></a><br><sub>No rule yet · <a href="../0009/mockups/light-routing-rules-empty.dc.html"><code>light-routing-rules-empty</code></a></sub></td></tr>
</table>

## Blocklists

The lists of names that minidns does not answer, such as ads and trackers, and whether each list is up to date.

<table>
<tr><td valign="top" width="416"><a href="light/blocklists.png"><img src="light/blocklists.png" width="400" alt="Blocklists with one list out of date, light"></a><br><sub>Blocklists with one list out of date, light · <a href="../0009/mockups/light-blocklists.dc.html"><code>light-blocklists</code></a></sub></td><td valign="top" width="416"><a href="dark/blocklists.png"><img src="dark/blocklists.png" width="400" alt="Blocklists with one list out of date, dark"></a><br><sub>Blocklists with one list out of date, dark · <a href="../0009/mockups/dark-blocklists.dc.html"><code>dark-blocklists</code></a></sub></td></tr>
</table>

States:

<table>
<tr><td valign="top" width="274"><a href="light/blocklists-list.png"><img src="light/blocklists-list.png" width="258" alt="One list opened"></a><br><sub>One list opened · <a href="../0009/mockups/light-blocklists-list.dc.html"><code>light-blocklists-list</code></a></sub></td><td valign="top" width="274"><a href="light/blocklists-adding.png"><img src="light/blocklists-adding.png" width="258" alt="A new list being fetched"></a><br><sub>A new list being fetched · <a href="../0009/mockups/light-blocklists-adding.dc.html"><code>light-blocklists-adding</code></a></sub></td><td valign="top" width="274"><a href="light/blocklists-off.png"><img src="light/blocklists-off.png" width="258" alt="A list was turned off, with “Undo”"></a><br><sub>A list was turned off, with “Undo” · <a href="../0009/mockups/light-blocklists-off.dc.html"><code>light-blocklists-off</code></a></sub></td></tr>
<tr><td valign="top" width="274"><a href="light/blocklists-refused.png"><img src="light/blocklists-refused.png" width="258" alt="A list that could not be used"></a><br><sub>A list that could not be used · <a href="../0009/mockups/light-blocklists-refused.dc.html"><code>light-blocklists-refused</code></a></sub></td><td valign="top" width="274"><a href="light/blocklists-empty.png"><img src="light/blocklists-empty.png" width="258" alt="No list yet"></a><br><sub>No list yet · <a href="../0009/mockups/light-blocklists-empty.dc.html"><code>light-blocklists-empty</code></a></sub></td></tr>
</table>

### Add a blocklist

<table>
<tr><td valign="top" width="416"><a href="light/blocklist-add.png"><img src="light/blocklist-add.png" width="400" alt="Add a blocklist, light"></a><br><sub>Add a blocklist, light · <a href="../0009/mockups/light-blocklist-add.dc.html"><code>light-blocklist-add</code></a></sub></td><td valign="top" width="416"><a href="dark/blocklist-add.png"><img src="dark/blocklist-add.png" width="400" alt="Add a blocklist, dark"></a><br><sub>Add a blocklist, dark · <a href="../0009/mockups/dark-blocklist-add.dc.html"><code>dark-blocklist-add</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/blocklist-add-error.png"><img src="light/blocklist-add-error.png" width="400" alt="An address that does not work"></a><br><sub>An address that does not work · <a href="../0009/mockups/light-blocklist-add-error.dc.html"><code>light-blocklist-add-error</code></a></sub></td></tr>
</table>

On a phone:

<table>
<tr><td valign="top" width="176"><a href="phone/light-blocklists-phone.png"><img src="phone/light-blocklists-phone.png" width="160" alt="Blocklists, light, on a phone"></a><br><sub>Blocklists, light · <a href="../0009/mockups/light-blocklists-phone.dc.html"><code>light-blocklists-phone</code></a></sub></td><td valign="top" width="176"><a href="phone/dark-blocklists-phone.png"><img src="phone/dark-blocklists-phone.png" width="160" alt="Blocklists, dark, on a phone"></a><br><sub>Blocklists, dark · <a href="../0009/mockups/dark-blocklists-phone.dc.html"><code>dark-blocklists-phone</code></a></sub></td></tr>
</table>

## Allowed and blocked

Names decided by hand: allowed although a list contains them, or blocked although no list does.

<table>
<tr><td valign="top" width="416"><a href="light/allowed-names.png"><img src="light/allowed-names.png" width="400" alt="Allowed names, light"></a><br><sub>Allowed names, light · <a href="../0009/mockups/light-allowed-names.dc.html"><code>light-allowed-names</code></a></sub></td><td valign="top" width="416"><a href="dark/allowed-names.png"><img src="dark/allowed-names.png" width="400" alt="Allowed names, dark"></a><br><sub>Allowed names, dark · <a href="../0009/mockups/dark-allowed-names.dc.html"><code>dark-allowed-names</code></a></sub></td></tr>
</table>

States:

<table>
<tr><td valign="top" width="274"><a href="light/allowed-names-name.png"><img src="light/allowed-names-name.png" width="258" alt="One allowed name opened"></a><br><sub>One allowed name opened · <a href="../0009/mockups/light-allowed-names-name.dc.html"><code>light-allowed-names-name</code></a></sub></td><td valign="top" width="274"><a href="light/allowed-names-add.png"><img src="light/allowed-names-add.png" width="258" alt="Allow a name"></a><br><sub>Allow a name · <a href="../0009/mockups/light-allowed-names-add.dc.html"><code>light-allowed-names-add</code></a></sub></td><td valign="top" width="274"><a href="light/allowed-names-block.png"><img src="light/allowed-names-block.png" width="258" alt="Block a name"></a><br><sub>Block a name · <a href="../0009/mockups/light-allowed-names-block.dc.html"><code>light-allowed-names-block</code></a></sub></td></tr>
<tr><td valign="top" width="274"><a href="light/allowed-names-blocked.png"><img src="light/allowed-names-blocked.png" width="258" alt="The names blocked by hand"></a><br><sub>The names blocked by hand · <a href="../0009/mockups/light-allowed-names-blocked.dc.html"><code>light-allowed-names-blocked</code></a></sub></td><td valign="top" width="274"><a href="light/allowed-names-removed.png"><img src="light/allowed-names-removed.png" width="258" alt="A name was removed, with “Undo”"></a><br><sub>A name was removed, with “Undo” · <a href="../0009/mockups/light-allowed-names-removed.dc.html"><code>light-allowed-names-removed</code></a></sub></td><td valign="top" width="274"><a href="light/allowed-names-empty.png"><img src="light/allowed-names-empty.png" width="258" alt="Nothing allowed yet"></a><br><sub>Nothing allowed yet · <a href="../0009/mockups/light-allowed-names-empty.dc.html"><code>light-allowed-names-empty</code></a></sub></td></tr>
</table>

## Cluster

The machines that answer DNS together: which one takes over, and what to do with changes that were not applied after nodes lost contact.

### Nodes

<table>
<tr><td valign="top" width="416"><a href="light/cluster.png"><img src="light/cluster.png" width="400" alt="Nodes of the cluster, one of them not answering, light"></a><br><sub>Nodes of the cluster, one of them not answering, light · <a href="../0009/mockups/light-cluster.dc.html"><code>light-cluster</code></a></sub></td><td valign="top" width="416"><a href="dark/cluster.png"><img src="dark/cluster.png" width="400" alt="Nodes of the cluster, one of them not answering, dark"></a><br><sub>Nodes of the cluster, one of them not answering, dark · <a href="../0009/mockups/dark-cluster.dc.html"><code>dark-cluster</code></a></sub></td></tr>
</table>

States:

<table>
<tr><td valign="top" width="274"><a href="light/cluster-node.png"><img src="light/cluster-node.png" width="258" alt="One node opened"></a><br><sub>One node opened · <a href="../0009/mockups/light-cluster-node.dc.html"><code>light-cluster-node</code></a></sub></td><td valign="top" width="274"><a href="light/cluster-advanced.png"><img src="light/cluster-advanced.png" width="258" alt="“Advanced” open: weights and links"></a><br><sub>“Advanced” open: weights and links · <a href="../0009/mockups/light-cluster-advanced.dc.html"><code>light-cluster-advanced</code></a></sub></td><td valign="top" width="274"><a href="light/cluster-safe-mode.png"><img src="light/cluster-safe-mode.png" width="258" alt="A node opened that is in safe mode"></a><br><sub>A node opened that is in safe mode · <a href="../0009/mockups/light-cluster-safe-mode.dc.html"><code>light-cluster-safe-mode</code></a></sub></td></tr>
<tr><td valign="top" width="274"><a href="light/cluster-remove.png"><img src="light/cluster-remove.png" width="258" alt="Removing a node"></a><br><sub>Removing a node · <a href="../0009/mockups/light-cluster-remove.dc.html"><code>light-cluster-remove</code></a></sub></td><td valign="top" width="274"><a href="light/cluster-off.png"><img src="light/cluster-off.png" width="258" alt="Clustering is off on this node"></a><br><sub>Clustering is off on this node · <a href="../0009/mockups/light-cluster-off.dc.html"><code>light-cluster-off</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/node-add.png"><img src="light/node-add.png" width="400" alt="Add a node, light"></a><br><sub>Add a node, light · <a href="../0009/mockups/light-node-add.dc.html"><code>light-node-add</code></a></sub></td><td valign="top" width="416"><a href="dark/node-add.png"><img src="dark/node-add.png" width="400" alt="Add a node, dark"></a><br><sub>Add a node, dark · <a href="../0009/mockups/dark-node-add.dc.html"><code>dark-node-add</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/node-add-progress.png"><img src="light/node-add-progress.png" width="400" alt="The node is being added"></a><br><sub>The node is being added · <a href="../0009/mockups/light-node-add-progress.dc.html"><code>light-node-add-progress</code></a></sub></td><td valign="top" width="416"><a href="light/node-add-failed.png"><img src="light/node-add-failed.png" width="400" alt="The node could not be added"></a><br><sub>The node could not be added · <a href="../0009/mockups/light-node-add-failed.dc.html"><code>light-node-add-failed</code></a></sub></td></tr>
</table>

### Changes that were not applied

<table>
<tr><td valign="top" width="416"><a href="light/not-applied.png"><img src="light/not-applied.png" width="400" alt="Changes from the other side of a split that were not applied, one row open, light"></a><br><sub>Changes from the other side of a split that were not applied, one row open, light · <a href="../0009/mockups/light-not-applied.dc.html"><code>light-not-applied</code></a></sub></td><td valign="top" width="416"><a href="dark/not-applied.png"><img src="dark/not-applied.png" width="400" alt="Changes from the other side of a split that were not applied, one row open, dark"></a><br><sub>Changes from the other side of a split that were not applied, one row open, dark · <a href="../0009/mockups/dark-not-applied.dc.html"><code>dark-not-applied</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="274"><a href="light/not-applied-discard.png"><img src="light/not-applied-discard.png" width="258" alt="Confirming that a change is discarded"></a><br><sub>Confirming that a change is discarded · <a href="../0009/mockups/light-not-applied-discard.dc.html"><code>light-not-applied-discard</code></a></sub></td><td valign="top" width="274"><a href="light/not-applied-apply.png"><img src="light/not-applied-apply.png" width="258" alt="Confirming “Apply anyway”, with both values"></a><br><sub>Confirming “Apply anyway”, with both values · <a href="../0009/mockups/light-not-applied-apply.dc.html"><code>light-not-applied-apply</code></a></sub></td><td valign="top" width="274"><a href="light/not-applied-reader.png"><img src="light/not-applied-reader.png" width="258" alt="As seen by someone who may not decide"></a><br><sub>As seen by someone who may not decide · <a href="../0009/mockups/light-not-applied-reader.dc.html"><code>light-not-applied-reader</code></a></sub></td></tr>
</table>

## Health

How busy minidns is, and whether everything works: graphs of the nodes and the cluster, and the checks that minidns makes of itself. Each node keeps its colour, and a click on a node in a legend keeps it highlighted in every graph.

### Nodes and cluster in graphs

<table>
<tr><td valign="top" width="416"><a href="light/health.png"><img src="light/health.png" width="400" alt="Graphs of all nodes, light"></a><br><sub>Graphs of all nodes, light · <a href="../0009/mockups/light-health.dc.html"><code>light-health</code></a></sub></td><td valign="top" width="416"><a href="dark/health.png"><img src="dark/health.png" width="400" alt="Graphs of all nodes, dark"></a><br><sub>Graphs of all nodes, dark · <a href="../0009/mockups/dark-health.dc.html"><code>dark-health</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/health-highlighted.png"><img src="light/health-highlighted.png" width="400" alt="pi-2 kept highlighted, light"></a><br><sub>pi-2 kept highlighted, light · <a href="../0009/mockups/light-health-highlighted.dc.html"><code>light-health-highlighted</code></a></sub></td><td valign="top" width="416"><a href="dark/health-highlighted.png"><img src="dark/health-highlighted.png" width="400" alt="pi-2 kept highlighted, dark"></a><br><sub>pi-2 kept highlighted, dark · <a href="../0009/mockups/dark-health-highlighted.dc.html"><code>dark-health-highlighted</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/health-cluster.png"><img src="light/health-cluster.png" width="400" alt="Who was primary, changes, and the time between the nodes, light"></a><br><sub>Who was primary, changes, and the time between the nodes, light · <a href="../0009/mockups/light-health-cluster.dc.html"><code>light-health-cluster</code></a></sub></td><td valign="top" width="416"><a href="dark/health-cluster.png"><img src="dark/health-cluster.png" width="400" alt="Who was primary, changes, and the time between the nodes, dark"></a><br><sub>Who was primary, changes, and the time between the nodes, dark · <a href="../0009/mockups/dark-health-cluster.dc.html"><code>dark-health-cluster</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="274"><a href="light/health-choose.png"><img src="light/health-choose.png" width="258" alt="Choosing the nodes to show"></a><br><sub>Choosing the nodes to show · <a href="../0009/mockups/light-health-choose.dc.html"><code>light-health-choose</code></a></sub></td><td valign="top" width="274"><a href="light/health-node.png"><img src="light/health-node.png" width="258" alt="One node"></a><br><sub>One node · <a href="../0009/mockups/light-health-node.dc.html"><code>light-health-node</code></a></sub></td><td valign="top" width="274"><a href="phone/light-health-phone.png"><img src="phone/light-health-phone.png" width="258" alt="Graphs on a phone"></a><br><sub>Graphs on a phone · <a href="../0009/mockups/light-health-phone.dc.html"><code>light-health-phone</code></a></sub></td></tr>
</table>

### Checks

<table>
<tr><td valign="top" width="416"><a href="light/health-checks.png"><img src="light/health-checks.png" width="400" alt="What needs attention, and what works, light"></a><br><sub>What needs attention, and what works, light · <a href="../0009/mockups/light-health-checks.dc.html"><code>light-health-checks</code></a></sub></td><td valign="top" width="416"><a href="dark/health-checks.png"><img src="dark/health-checks.png" width="400" alt="What needs attention, and what works, dark"></a><br><sub>What needs attention, and what works, dark · <a href="../0009/mockups/dark-health-checks.dc.html"><code>dark-health-checks</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="274"><a href="light/health-checks-all.png"><img src="light/health-checks-all.png" width="258" alt="All checks, opened"></a><br><sub>All checks, opened · <a href="../0009/mockups/light-health-checks-all.dc.html"><code>light-health-checks-all</code></a></sub></td><td valign="top" width="274"><a href="light/health-checks-fine.png"><img src="light/health-checks-fine.png" width="258" alt="Nothing needs attention"></a><br><sub>Nothing needs attention · <a href="../0009/mockups/light-health-checks-fine.dc.html"><code>light-health-checks-fine</code></a></sub></td><td valign="top" width="274"><a href="light/health-after-change.png"><img src="light/health-after-change.png" width="258" alt="DNS stopped after a change, with “Undo”"></a><br><sub>DNS stopped after a change, with “Undo” · <a href="../0009/mockups/light-health-after-change.dc.html"><code>light-health-after-change</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="274"><a href="phone/light-health-checks-phone.png"><img src="phone/light-health-checks-phone.png" width="258" alt="Checks on a phone"></a><br><sub>Checks on a phone · <a href="../0009/mockups/light-health-checks-phone.dc.html"><code>light-health-checks-phone</code></a></sub></td></tr>
</table>

### Safe mode

<table>
<tr><td valign="top" width="416"><a href="light/safe-mode.png"><img src="light/safe-mode.png" width="400" alt="Safe mode: pi-1 only forwards after 3 failed starts, light"></a><br><sub>Safe mode: pi-1 only forwards after 3 failed starts, light · <a href="../0009/mockups/light-safe-mode.dc.html"><code>light-safe-mode</code></a></sub></td><td valign="top" width="416"><a href="dark/safe-mode.png"><img src="dark/safe-mode.png" width="400" alt="Safe mode: pi-1 only forwards after 3 failed starts, dark"></a><br><sub>Safe mode: pi-1 only forwards after 3 failed starts, dark · <a href="../0009/mockups/dark-safe-mode.dc.html"><code>dark-safe-mode</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/safe-mode-failing.png"><img src="light/safe-mode-failing.png" width="400" alt="“Start normally” failed again"></a><br><sub>“Start normally” failed again · <a href="../0009/mockups/light-safe-mode-failing.dc.html"><code>light-safe-mode-failing</code></a></sub></td><td valign="top" width="416"><a href="light/safe-mode-reader.png"><img src="light/safe-mode-reader.png" width="400" alt="As seen by someone who may not start it normally"></a><br><sub>As seen by someone who may not start it normally · <a href="../0009/mockups/light-safe-mode-reader.dc.html"><code>light-safe-mode-reader</code></a></sub></td></tr>
</table>

## Settings and users

How minidns behaves, where each value comes from, and who may sign in and change what.

### Settings

<table>
<tr><td valign="top" width="416"><a href="light/settings.png"><img src="light/settings.png" width="400" alt="Settings, light"></a><br><sub>Settings, light · <a href="../0009/mockups/light-settings.dc.html"><code>light-settings</code></a></sub></td><td valign="top" width="416"><a href="dark/settings.png"><img src="dark/settings.png" width="400" alt="Settings, dark"></a><br><sub>Settings, dark · <a href="../0009/mockups/dark-settings.dc.html"><code>dark-settings</code></a></sub></td></tr>
</table>

States:

<table>
<tr><td valign="top" width="416"><a href="light/settings-edit.png"><img src="light/settings-edit.png" width="400" alt="One setting opened, with a new value for all nodes"></a><br><sub>One setting opened, with a new value for all nodes · <a href="../0009/mockups/light-settings-edit.dc.html"><code>light-settings-edit</code></a></sub></td><td valign="top" width="416"><a href="light/settings-node.png"><img src="light/settings-node.png" width="400" alt="A value for one node"></a><br><sub>A value for one node · <a href="../0009/mockups/light-settings-node.dc.html"><code>light-settings-node</code></a></sub></td></tr>
<tr><td valign="top" width="416"><a href="light/settings-password.png"><img src="light/settings-password.png" width="400" alt="Changing your own password"></a><br><sub>Changing your own password · <a href="../0009/mockups/light-settings-password.dc.html"><code>light-settings-password</code></a></sub></td><td valign="top" width="416"><a href="light/settings-keys.png"><img src="light/settings-keys.png" width="400" alt="All settings by their key"></a><br><sub>All settings by their key · <a href="../0009/mockups/light-settings-keys.dc.html"><code>light-settings-keys</code></a></sub></td></tr>
</table>

### Users and tokens

<table>
<tr><td valign="top" width="416"><a href="light/users.png"><img src="light/users.png" width="400" alt="Users, light"></a><br><sub>Users, light · <a href="../0009/mockups/light-users.dc.html"><code>light-users</code></a></sub></td><td valign="top" width="416"><a href="dark/users.png"><img src="dark/users.png" width="400" alt="Users, dark"></a><br><sub>Users, dark · <a href="../0009/mockups/dark-users.dc.html"><code>dark-users</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="274"><a href="light/users-user.png"><img src="light/users-user.png" width="258" alt="One user opened"></a><br><sub>One user opened · <a href="../0009/mockups/light-users-user.dc.html"><code>light-users-user</code></a></sub></td><td valign="top" width="274"><a href="light/users-add.png"><img src="light/users-add.png" width="258" alt="Add a user"></a><br><sub>Add a user · <a href="../0009/mockups/light-users-add.dc.html"><code>light-users-add</code></a></sub></td><td valign="top" width="274"><a href="light/users-token.png"><img src="light/users-token.png" width="258" alt="A new token, shown once"></a><br><sub>A new token, shown once · <a href="../0009/mockups/light-users-token.dc.html"><code>light-users-token</code></a></sub></td></tr>
<tr><td valign="top" width="274"><a href="light/users-token-open.png"><img src="light/users-token-open.png" width="258" alt="One token opened"></a><br><sub>One token opened · <a href="../0009/mockups/light-users-token-open.dc.html"><code>light-users-token-open</code></a></sub></td><td valign="top" width="274"><a href="light/users-demote.png"><img src="light/users-demote.png" width="258" alt="Taking the root role from a user"></a><br><sub>Taking the root role from a user · <a href="../0009/mockups/light-users-demote.dc.html"><code>light-users-demote</code></a></sub></td></tr>
</table>

## First-run setup

The three steps after installing: make the server yours, choose where unknown names are asked, and choose what to block. Then the dashboard waits for the first query.

<table>
<tr><td valign="top" width="416"><a href="light/setup-1.png"><img src="light/setup-1.png" width="400" alt="Step 1: setup code and first user, light"></a><br><sub>Step 1: setup code and first user, light · <a href="../0009/mockups/light-setup-1.dc.html"><code>light-setup-1</code></a></sub></td><td valign="top" width="416"><a href="dark/setup-1.png"><img src="dark/setup-1.png" width="400" alt="Step 1: setup code and first user, dark"></a><br><sub>Step 1: setup code and first user, dark · <a href="../0009/mockups/dark-setup-1.dc.html"><code>dark-setup-1</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/setup-1-error.png"><img src="light/setup-1-error.png" width="400" alt="A setup code that is not right"></a><br><sub>A setup code that is not right · <a href="../0009/mockups/light-setup-1-error.dc.html"><code>light-setup-1-error</code></a></sub></td><td valign="top" width="416"><a href="light/setup-1-join.png"><img src="light/setup-1-join.png" width="400" alt="Joining an existing cluster instead"></a><br><sub>Joining an existing cluster instead · <a href="../0009/mockups/light-setup-1-join.dc.html"><code>light-setup-1-join</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/setup-2.png"><img src="light/setup-2.png" width="400" alt="Step 2: where to ask for unknown names, light"></a><br><sub>Step 2: where to ask for unknown names, light · <a href="../0009/mockups/light-setup-2.dc.html"><code>light-setup-2</code></a></sub></td><td valign="top" width="416"><a href="dark/setup-2.png"><img src="dark/setup-2.png" width="400" alt="Step 2: where to ask for unknown names, dark"></a><br><sub>Step 2: where to ask for unknown names, dark · <a href="../0009/mockups/dark-setup-2.dc.html"><code>dark-setup-2</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/setup-3.png"><img src="light/setup-3.png" width="400" alt="Step 3: what to block, light"></a><br><sub>Step 3: what to block, light · <a href="../0009/mockups/light-setup-3.dc.html"><code>light-setup-3</code></a></sub></td><td valign="top" width="416"><a href="dark/setup-3.png"><img src="dark/setup-3.png" width="400" alt="Step 3: what to block, dark"></a><br><sub>Step 3: what to block, dark · <a href="../0009/mockups/dark-setup-3.dc.html"><code>dark-setup-3</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/setup-4.png"><img src="light/setup-4.png" width="400" alt="After setup: waiting for the first query, light"></a><br><sub>After setup: waiting for the first query, light · <a href="../0009/mockups/light-setup-4.dc.html"><code>light-setup-4</code></a></sub></td><td valign="top" width="416"><a href="dark/setup-4.png"><img src="dark/setup-4.png" width="400" alt="After setup: waiting for the first query, dark"></a><br><sub>After setup: waiting for the first query, dark · <a href="../0009/mockups/dark-setup-4.dc.html"><code>dark-setup-4</code></a></sub></td></tr>
</table>

<table>
<tr><td valign="top" width="416"><a href="light/setup-4-first-query.png"><img src="light/setup-4-first-query.png" width="400" alt="The first query has arrived"></a><br><sub>The first query has arrived · <a href="../0009/mockups/light-setup-4-first-query.dc.html"><code>light-setup-4-first-query</code></a></sub></td><td valign="top" width="416"><a href="light/setup-4-router.png"><img src="light/setup-4-router.png" width="400" alt="How to change the DNS server in a router"></a><br><sub>How to change the DNS server in a router · <a href="../0009/mockups/light-setup-4-router.dc.html"><code>light-setup-4-router</code></a></sub></td></tr>
</table>

On a phone:

<table>
<tr><td valign="top" width="176"><a href="phone/light-setup-1-phone.png"><img src="phone/light-setup-1-phone.png" width="160" alt="Step 1, light, on a phone"></a><br><sub>Step 1, light · <a href="../0009/mockups/light-setup-1-phone.dc.html"><code>light-setup-1-phone</code></a></sub></td><td valign="top" width="176"><a href="phone/dark-setup-1-phone.png"><img src="phone/dark-setup-1-phone.png" width="160" alt="Step 1, dark, on a phone"></a><br><sub>Step 1, dark · <a href="../0009/mockups/dark-setup-1-phone.dc.html"><code>dark-setup-1-phone</code></a></sub></td></tr>
</table>

## Menus and top bar

The frame around every page: sidebar, search, the status of the server, banners for states of the whole server, and the account menu.

<table>
<tr><td valign="top" width="416"><a href="light/shell-states.png"><img src="light/shell-states.png" width="400" alt="Banners in order of urgency, and what the top bar opens, light"></a><br><sub>Banners in order of urgency, and what the top bar opens, light · <a href="../0009/mockups/light-shell-states.dc.html"><code>light-shell-states</code></a></sub></td><td valign="top" width="416"><a href="dark/shell-states.png"><img src="dark/shell-states.png" width="400" alt="Banners in order of urgency, and what the top bar opens, dark"></a><br><sub>Banners in order of urgency, and what the top bar opens, dark · <a href="../0009/mockups/dark-shell-states.dc.html"><code>dark-shell-states</code></a></sub></td></tr>
<tr><td valign="top" width="416"><a href="light/shell-collapsed.png"><img src="light/shell-collapsed.png" width="400" alt="The sidebar collapsed to its icons, with one name shown, light"></a><br><sub>The sidebar collapsed to its icons, with one name shown, light · <a href="../0009/mockups/light-shell-collapsed.dc.html"><code>light-shell-collapsed</code></a></sub></td><td valign="top" width="416"><a href="dark/shell-collapsed.png"><img src="dark/shell-collapsed.png" width="400" alt="The sidebar collapsed to its icons, with one name shown, dark"></a><br><sub>The sidebar collapsed to its icons, with one name shown, dark · <a href="../0009/mockups/dark-shell-collapsed.dc.html"><code>dark-shell-collapsed</code></a></sub></td></tr>
</table>

<details>
<summary>Open: The frame at 768 px wide, light (a tall image)</summary>
<br>

<table>
<tr><td valign="top" width="416"><a href="light/shell-768.png"><img src="light/shell-768.png" width="400" alt="The frame at 768 px wide, light"></a><br><sub>The frame at 768 px wide, light · <a href="../0009/mockups/light-shell-768.dc.html"><code>light-shell-768</code></a></sub></td></tr>
</table>

</details>

<details>
<summary>Open: The frame at 768 px wide, dark (a tall image)</summary>
<br>

<table>
<tr><td valign="top" width="416"><a href="dark/shell-768.png"><img src="dark/shell-768.png" width="400" alt="The frame at 768 px wide, dark"></a><br><sub>The frame at 768 px wide, dark · <a href="../0009/mockups/dark-shell-768.dc.html"><code>dark-shell-768</code></a></sub></td></tr>
</table>

</details>

On a phone:

<table>
<tr><td valign="top" width="176"><a href="phone/light-shell-phone-menu.png"><img src="phone/light-shell-phone-menu.png" width="160" alt="The menu, light, on a phone"></a><br><sub>The menu, light · <a href="../0009/mockups/light-shell-phone-menu.dc.html"><code>light-shell-phone-menu</code></a></sub></td><td valign="top" width="176"><a href="phone/light-shell-phone-banner.png"><img src="phone/light-shell-phone-banner.png" width="160" alt="A banner, light, on a phone"></a><br><sub>A banner, light · <a href="../0009/mockups/light-shell-phone-banner.dc.html"><code>light-shell-phone-banner</code></a></sub></td><td valign="top" width="176"><a href="phone/dark-shell-phone-menu.png"><img src="phone/dark-shell-phone-menu.png" width="160" alt="The menu, dark, on a phone"></a><br><sub>The menu, dark · <a href="../0009/mockups/dark-shell-phone-menu.dc.html"><code>dark-shell-phone-menu</code></a></sub></td><td valign="top" width="176"><a href="phone/dark-shell-phone-banner.png"><img src="phone/dark-shell-phone-banner.png" width="160" alt="A banner, dark, on a phone"></a><br><sub>A banner, dark · <a href="../0009/mockups/dark-shell-phone-banner.dc.html"><code>dark-shell-phone-banner</code></a></sub></td></tr>
</table>

## Shared parts

The building blocks every page is made from: fields, buttons, tables, drawers, dialogs and the states of a list. A page that needs something new gets it here first.

<details>
<summary>Open: Parts 1: forms, controls and reading, light (a tall image)</summary>
<br>

<table>
<tr><td valign="top" width="416"><a href="light/parts.png"><img src="light/parts.png" width="400" alt="Parts 1: forms, controls and reading, light"></a><br><sub>Parts 1: forms, controls and reading, light · <a href="../0009/mockups/light-parts.dc.html"><code>light-parts</code></a></sub></td></tr>
</table>

</details>

<details>
<summary>Open: Parts 1: forms, controls and reading, dark (a tall image)</summary>
<br>

<table>
<tr><td valign="top" width="416"><a href="dark/parts.png"><img src="dark/parts.png" width="400" alt="Parts 1: forms, controls and reading, dark"></a><br><sub>Parts 1: forms, controls and reading, dark · <a href="../0009/mockups/dark-parts.dc.html"><code>dark-parts</code></a></sub></td></tr>
</table>

</details>

<details>
<summary>Open: Parts 2: lists, dialogs and states, light (a tall image)</summary>
<br>

<table>
<tr><td valign="top" width="416"><a href="light/parts-lists.png"><img src="light/parts-lists.png" width="400" alt="Parts 2: lists, dialogs and states, light"></a><br><sub>Parts 2: lists, dialogs and states, light · <a href="../0009/mockups/light-parts-lists.dc.html"><code>light-parts-lists</code></a></sub></td></tr>
</table>

</details>

<details>
<summary>Open: Parts 2: lists, dialogs and states, dark (a tall image)</summary>
<br>

<table>
<tr><td valign="top" width="416"><a href="dark/parts-lists.png"><img src="dark/parts-lists.png" width="400" alt="Parts 2: lists, dialogs and states, dark"></a><br><sub>Parts 2: lists, dialogs and states, dark · <a href="../0009/mockups/dark-parts-lists.dc.html"><code>dark-parts-lists</code></a></sub></td></tr>
</table>

</details>

On a phone:

<details>
<summary>Open: Parts on a phone, light (a tall image)</summary>
<br>

<table>
<tr><td valign="top" width="236"><a href="phone/light-parts-phone.png"><img src="phone/light-parts-phone.png" width="220" alt="Parts on a phone, light"></a><br><sub>Parts on a phone, light · <a href="../0009/mockups/light-parts-phone.dc.html"><code>light-parts-phone</code></a></sub></td></tr>
</table>

</details>

<details>
<summary>Open: Parts on a phone, dark (a tall image)</summary>
<br>

<table>
<tr><td valign="top" width="236"><a href="phone/dark-parts-phone.png"><img src="phone/dark-parts-phone.png" width="220" alt="Parts on a phone, dark"></a><br><sub>Parts on a phone, dark · <a href="../0009/mockups/dark-parts-phone.dc.html"><code>dark-parts-phone</code></a></sub></td></tr>
</table>

</details>
