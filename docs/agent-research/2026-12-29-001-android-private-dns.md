# How Android Private DNS finds its server

- Date: 2026-12-29
- Related: [RFC 0010](../rfc/0010-dns-engine.md)

## Question

Android's Private DNS setting takes a hostname such as `one.one.one.one`. Which DNS server does Android
use to look up that name, and is it hardcoded to Google's? What does this mean for minidns?

## Conclusions

- The bootstrap server is not hardcoded. Android looks the name up in plain DNS, using the servers
  the network gave it.
- That lookup can be tampered with, but the result is then checked: the TLS certificate must match the
  hostname. A false answer can block Private DNS, not impersonate the provider.
- With a hostname set, Android does not fall back to plain DNS. In Automatic mode it does.
- Android has a hardcoded list of DoH providers with addresses. It is used to choose DoH over DoT, not
  to look up the hostname.
- minidns cannot copy this approach for its own upstreams, because the network's DNS server may be
  minidns itself.

## Method

The Android source was read at the latest public `main` commit of each module. Nothing was compiled or
run, and no device was tested. These public branches had no newer commits, so current devices may
differ.

| Module | Commit | Date |
| --- | --- | --- |
| NetworkStack | `83ea07ed9489` | 2025-03-23 |
| DnsResolver | `4d70e9efa5ae` | 2025-03-24 |
| Connectivity | `2519a7873152` | 2025-03-27 |

## Verified in source

| | Provider hostname ("strict") | Automatic ("opportunistic") |
| --- | --- | --- |
| Encrypted server | [Addresses found for the hostname][servers] | [The network's own DNS servers][servers] |
| Hostname checked in the certificate (DoT) | [Yes, or the handshake fails][verify] | [No, as the name is empty][servers] |
| Falls back to plain DNS | [No][strict] | [Yes][opp] |

### Looking up the hostname

- The lookup is commented ["Do a blocking DNS resolution using the network-assigned
  nameservers"][lookup]. It runs on a [network handle that bypasses Private DNS][bypass].
- A newer asynchronous path [sends its A and AAAA queries on the same handle][async].
- If the lookup fails, it is [tried again with a doubling delay][backoff], [from 1 s up to
  10 minutes][delays].

### When the encrypted server cannot be reached

- With a hostname set, a query [waits up to 4.2 s][strict] (42 checks, 100 ms apart) for a validated
  server.
- Google's announcement says Android then [marks the network as "No internet access"][blog].

### The hardcoded DoH list

- The [list][list] holds Google, Google DNS64, Cloudflare and two test entries, each with addresses, a
  hostname and a DoH URL.
- It is [consulted only when the network gave no DoH details through DDR][ddr] (discovery of
  designated resolvers, RFC 9462).
- Cloudflare's IPv4 entries are `104.16.248.249` and `104.16.249.249`, not `1.1.1.1`.

## Inferred for minidns

- **Its own upstreams.** A DoT or DoH upstream given by name needs an address from somewhere other than
  minidns, or the lookup loops. RFC 0010 already requires bootstrap addresses for this.
- **Phones with a hostname set bypass minidns.** They ask it only for the provider's name, so ad
  blocking and local names do not apply to them. Blocking that name would stop this, but the phone
  would report no internet access until the setting is changed.
- **Phones on Automatic use minidns.** If it served DoT on port 853, they could encrypt their queries
  without any setup, and would not check the certificate's name.

## Not verified

- Behaviour on a real device, on any Android version, or on versions changed by a manufacturer.
- Source newer than the commits above.
- How certificates are checked when DoH is used instead of DoT.
- Private DNS together with a VPN.

## Sources

- [DNS over TLS support in Android P][blog], Android Developers Blog, 2018
- Android Open Source Project: [NetworkStack][lookup], [DnsResolver][list], [Connectivity][servers]

[blog]: https://android-developers.googleblog.com/2018/04/dns-over-tls-support-in-android-p.html
[lookup]: https://android.googlesource.com/platform/packages/modules/NetworkStack/+/83ea07ed94890b52265e07d6760c7ed8f4cbd344/src/com/android/server/connectivity/NetworkMonitor.java#1759
[bypass]: https://android.googlesource.com/platform/packages/modules/NetworkStack/+/83ea07ed94890b52265e07d6760c7ed8f4cbd344/src/com/android/server/connectivity/NetworkMonitor.java#642
[async]: https://android.googlesource.com/platform/packages/modules/NetworkStack/+/83ea07ed94890b52265e07d6760c7ed8f4cbd344/src/com/android/server/connectivity/NetworkMonitor.java#1965
[backoff]: https://android.googlesource.com/platform/packages/modules/NetworkStack/+/83ea07ed94890b52265e07d6760c7ed8f4cbd344/src/com/android/server/connectivity/NetworkMonitor.java#1780
[delays]: https://android.googlesource.com/platform/packages/modules/NetworkStack/+/83ea07ed94890b52265e07d6760c7ed8f4cbd344/src/com/android/server/connectivity/NetworkMonitor.java#445
[servers]: https://android.googlesource.com/platform/packages/modules/Connectivity/+/2519a78731526d2eb20ae8812acdcab6ef7a09b6/service/src/com/android/server/connectivity/DnsManager.java#386
[verify]: https://android.googlesource.com/platform/packages/modules/DnsResolver/+/4d70e9efa5ae4b5eae682e5267fa09a2d694d23e/DnsTlsSocket.cpp#238
[strict]: https://android.googlesource.com/platform/packages/modules/DnsResolver/+/4d70e9efa5ae4b5eae682e5267fa09a2d694d23e/res_send.cpp#1375
[opp]: https://android.googlesource.com/platform/packages/modules/DnsResolver/+/4d70e9efa5ae4b5eae682e5267fa09a2d694d23e/res_send.cpp#1366
[list]: https://android.googlesource.com/platform/packages/modules/DnsResolver/+/4d70e9efa5ae4b5eae682e5267fa09a2d694d23e/PrivateDnsConfiguration.h#276
[ddr]: https://android.googlesource.com/platform/packages/modules/DnsResolver/+/4d70e9efa5ae4b5eae682e5267fa09a2d694d23e/PrivateDnsConfiguration.cpp#667
