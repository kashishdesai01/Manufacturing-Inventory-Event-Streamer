import { describe, it, expect } from 'vitest';
import { render, screen } from '@testing-library/react';
import App from './App';

describe('App Component', () => {
  it('renders the header correctly', () => {
    render(<App />);
    expect(screen.getByText('Manufacturing Control')).toBeDefined();
    expect(screen.getByText('TESLA EVENT STREAMER ARCHITECTURE')).toBeDefined();
  });

  it('displays the system online badge', () => {
    render(<App />);
    expect(screen.getByText('SYSTEM ONLINE')).toBeDefined();
  });
});
