import { mount } from 'svelte'
import '../src/ui/tokens.css'
import '../src/ui/base.css'
import Gallery from './Gallery.svelte'

mount(Gallery, { target: document.getElementById('app')! })
