import { mount } from 'svelte';
import App from './App.svelte';
import { registerWorker } from './model/install.svelte';
import './styles.css';

mount(App, { target: document.getElementById('app')! });
registerWorker();
