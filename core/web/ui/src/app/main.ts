import { mount } from 'svelte';
import App from './App.svelte';
import { WaitingPage } from '@/pages/waiting';
import { registerWorker } from './model/install.svelte';
import './styles.css';

// 'jaira web' answers both addresses with this one build.
mount(location.pathname === '/waiting' ? WaitingPage : App, { target: document.getElementById('app')! });
registerWorker();
