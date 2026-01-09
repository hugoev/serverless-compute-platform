import { Bell, Github, User, Zap } from 'lucide-react';
import './Header.css';

export function Header() {
    return (
        <header className="header">
            <div className="header-left">
                <div className="logo">
                    <div className="logo-icon">
                        <Zap size={20} />
                    </div>
                    <span className="logo-text">SCP</span>
                    <span className="logo-subtitle">Serverless Platform</span>
                </div>
            </div>

            <nav className="header-nav">
                <a href="#" className="nav-link active">Functions</a>
                <a href="#" className="nav-link">Deployments</a>
                <a href="#" className="nav-link">Monitoring</a>
                <a href="#" className="nav-link">Settings</a>
            </nav>

            <div className="header-right">
                <a
                    href="https://github.com"
                    target="_blank"
                    rel="noopener noreferrer"
                    className="header-icon-btn"
                >
                    <Github size={18} />
                </a>
                <button className="header-icon-btn notification-btn">
                    <Bell size={18} />
                    <span className="notification-dot" />
                </button>
                <button className="header-avatar">
                    <User size={18} />
                </button>
            </div>
        </header>
    );
}
