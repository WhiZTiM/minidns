import { mount } from 'svelte'
import '../src/ui/tokens.css'
import '../src/ui/base.css'
import Blocklists from './Blocklists.svelte'
import Gallery from './Gallery.svelte'
import QueryLog from './QueryLog.svelte'
import RecordAnswers from './RecordAnswers.svelte'
import Zone from './Zone.svelte'

const pages = { blocklists: Blocklists, zone: Zone, 'query-log': QueryLog, 'record-answers': RecordAnswers }
const name = new URLSearchParams(location.search).get('page')

mount(pages[name as keyof typeof pages] ?? Gallery, { target: document.getElementById('app')! })
