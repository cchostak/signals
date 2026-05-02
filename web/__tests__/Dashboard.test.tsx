import { render, screen, waitFor } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import DashboardPage from '@/app/page'

// Mock fetch
const mockFetch = vi.fn()
vi.stubGlobal('fetch', mockFetch)

describe('DashboardPage', () => {
  beforeEach(() => {
    mockFetch.mockClear()
  })

  it('renders loading state initially', async () => {
    mockFetch.mockImplementation(() => new Promise(() => {})) // Never resolves
    render(<DashboardPage />)
    expect(screen.getByText(/Loading incidents/i)).toBeDefined()
  })

  it('renders incidents after loading', async () => {
    const mockIncidents = {
      incidents: [
        {
          id: '1',
          title: 'Database Outage',
          severity: 'critical',
          status: 'open',
          service_name: 'postgres',
          created_at: new Date().toISOString(),
        }
      ]
    }

    const mockStats = {
      open_count: 1,
      investigating_count: 0,
      resolved_today: 0,
      critical_count: 1,
      avg_mtta_seconds: 60,
      avg_mttr_seconds: 3600
    }

    mockFetch.mockImplementation((url: string) => {
      if (url.includes('/incidents')) {
        return Promise.resolve({
          ok: true,
          json: () => Promise.resolve(mockIncidents)
        })
      }
      if (url.includes('/stats')) {
        return Promise.resolve({
          ok: true,
          json: () => Promise.resolve(mockStats)
        })
      }
      return Promise.reject(new Error('Unknown URL'))
    })

    render(<DashboardPage />)
    
    await waitFor(() => {
      expect(screen.getByText('Database Outage')).toBeDefined()
    })

    expect(screen.getByText('postgres')).toBeDefined()
    expect(screen.getByTestId('stat-active').textContent).toBe('1')
  })

  it('renders empty state when no incidents', async () => {
    mockFetch.mockImplementation(() => Promise.resolve({
      ok: true,
      json: () => Promise.resolve({ incidents: [] })
    }))

    render(<DashboardPage />)

    await waitFor(() => {
      expect(screen.getByText(/All clear/i)).toBeDefined()
    })
  })
})
