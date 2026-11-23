import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { WorkspaceApp } from './WorkspaceApp';
import './style.css';
import './dashboard.css';
import './workspace.css';
import './responsive.css';

createRoot(document.getElementById('root')!).render(<StrictMode><WorkspaceApp /></StrictMode>);
