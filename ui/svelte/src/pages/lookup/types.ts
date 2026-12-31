import type { QueryType } from '../../api/lookup'

export const queryTypes: Record<QueryType, string> = {
  A: 'IPv4 address (A)',
  AAAA: 'IPv6 address (AAAA)',
  CNAME: 'Alias (CNAME)',
  MX: 'Mail server (MX)',
  TXT: 'Text (TXT)',
}
