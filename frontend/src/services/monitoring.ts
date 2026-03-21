export interface LogEntry {
  timestamp: string;
  level: 'debug' | 'info' | 'warn' | 'error' | 'critical';
  message: string;
  context?: Record<string, unknown>;
  userId?: string;
  sessionId?: string;
  url?: string;
  userAgent?: string;
}

export interface PerformanceMetric {
  name: string;
  value: number;
  unit: 'ms' | 'bytes' | 'count';
  timestamp: string;
  page?: string;
  userId?: string;
}

export interface ErrorReport {
  id: string;
  message: string;
  stack?: string;
  severity: 'low' | 'medium' | 'high' | 'critical';
  timestamp: string;
  userId?: string;
  metadata: {
    browser: string;
    os: string;
    url: string;
    userAgent: string;
  };
  breadcrumbs?: LogEntry[];
}

class MonitoringService {
  private static instance: MonitoringService;
  private logs: LogEntry[] = [];
  private performanceMetrics: PerformanceMetric[] = [];
  private errorQueue: ErrorReport[] = [];
  private sessionId: string;
  private userId?: string;
  private apiEndpoint: string;
  private flushInterval: number = 5000;
  private maxQueueSize: number = 50;
  private flushTimer?: ReturnType<typeof setInterval>;

  private constructor() {
    this.sessionId = this.generateSessionId();
    this.apiEndpoint = import.meta.env.VITE_API_BASE_URL || '/api';
    this.init();
  }

  public static getInstance(): MonitoringService {
    if (!MonitoringService.instance) {
      MonitoringService.instance = new MonitoringService();
    }
    return MonitoringService.instance;
  }

  private init(): void {
    if (typeof window === 'undefined') return;

    this.setupErrorHandlers();
    this.setupPerformanceObserver();
    this.setupVisibilityHandler();
    this.startFlushTimer();

    this.info('Monitoring service initialized', {
      sessionId: this.sessionId,
      environment: import.meta.env.MODE,
    });
  }

  private generateSessionId(): string {
    return `${Date.now()}-${Math.random().toString(36).substring(2, 9)}`;
  }

  private setupErrorHandlers(): void {
    window.onerror = (message, source, lineno, colno, error) => {
      this.error('Uncaught error', {
        message,
        source,
        lineno,
        colno,
        stack: error?.stack,
      });
      return false;
    };

    window.onunhandledrejection = (event) => {
      this.error('Unhandled promise rejection', {
        reason: event.reason?.message || String(event.reason),
        stack: event.reason?.stack,
      });
    };

    window.addEventListener('error', (event) => {
      if (event.target !== window) return;
      this.error('Window error', {
        message: event.message,
        lineno: event.lineno,
        colno: event.colno,
      });
    });
  }

  private setupPerformanceObserver(): void {
    if (!('PerformanceObserver' in window)) return;

    const observer = new PerformanceObserver((list) => {
      for (const entry of list.getEntries()) {
        if (entry.entryType === 'navigation') {
          const nav = entry as PerformanceNavigationTiming;
          this.recordMetric('page_load_time', nav.loadEventEnd - nav.fetchStart, 'ms', window.location.pathname);
          this.recordMetric('dom_content_loaded', nav.domContentLoadedEventEnd - nav.fetchStart, 'ms', window.location.pathname);
          this.recordMetric('first_paint', nav.responseStart - nav.fetchStart, 'ms', window.location.pathname);
        }
        if (entry.entryType === 'largest-contentful-paint') {
          this.recordMetric('lcp', entry.startTime, 'ms', window.location.pathname);
        }
        if (entry.entryType === 'cls') {
          const clsEntry = entry as unknown as { value: number };
          this.recordMetric('cls', clsEntry.value, 'count', window.location.pathname);
        }
        if (entry.entryType === 'first-input') {
          const fidEntry = entry as PerformanceEventTiming;
          this.recordMetric('input_delay', fidEntry.processingStart - fidEntry.startTime, 'ms', window.location.pathname);
        }
      }
    });

    try {
      observer.observe({ entryTypes: ['navigation', 'largest-contentful-paint', 'cls', 'first-input'] });
    } catch {
      console.warn('Some performance metrics not supported');
    }
  }

  private setupVisibilityHandler(): void {
    document.addEventListener('visibilitychange', () => {
      if (document.visibilityState === 'hidden') {
        this.info('Page hidden', { sessionDuration: Date.now() - parseInt(this.sessionId.split('-')[0]) });
        this.flush();
      }
    });

    window.addEventListener('beforeunload', () => {
      this.flush();
    });
  }

  private startFlushTimer(): void {
    this.flushTimer = setInterval(() => {
      this.flush();
    }, this.flushInterval);
  }

  public setUser(userId: string): void {
    this.userId = userId;
    this.info('User session started', { userId });
  }

  public clearUser(): void {
    if (this.userId) {
      this.info('User session ended', { userId: this.userId });
      this.userId = undefined;
    }
  }

  public debug(message: string, context?: Record<string, unknown>): void {
    this.log('debug', message, context);
  }

  public info(message: string, context?: Record<string, unknown>): void {
    this.log('info', message, context);
  }

  public warn(message: string, context?: Record<string, unknown>): void {
    this.log('warn', message, context);
  }

  public error(message: string, context?: Record<string, unknown>): void {
    this.log('error', message, context);
    this.reportError(message, context);
  }

  public critical(message: string, context?: Record<string, unknown>): void {
    this.log('critical', message, context);
    this.reportError(message, context, 'critical');
  }

  private log(level: LogEntry['level'], message: string, context?: Record<string, unknown>): void {
    const entry: LogEntry = {
      timestamp: new Date().toISOString(),
      level,
      message,
      context,
      userId: this.userId,
      sessionId: this.sessionId,
      url: window.location.href,
      userAgent: navigator.userAgent,
    };

    this.logs.push(entry);

    if (import.meta.env.DEV) {
      console.log(`[${level.toUpperCase()}]`, message, context || '');
    }

    if (this.logs.length >= this.maxQueueSize) {
      this.flush();
    }
  }

  private recordMetric(name: string, value: number, unit: PerformanceMetric['unit'], page?: string): void {
    const metric: PerformanceMetric = {
      name,
      value,
      unit,
      timestamp: new Date().toISOString(),
      page,
      userId: this.userId,
    };

    this.performanceMetrics.push(metric);

    if (import.meta.env.DEV) {
      console.log(`[METRIC] ${name}: ${value}${unit}`, { page });
    }

    if (this.performanceMetrics.length >= this.maxQueueSize) {
      this.flush();
    }
  }

  private reportError(message: string, _context?: Record<string, unknown>, severity: ErrorReport['severity'] = 'medium'): void {
    const report: ErrorReport = {
      id: `err-${Date.now()}-${Math.random().toString(36).substring(2, 9)}`,
      message,
      severity,
      timestamp: new Date().toISOString(),
      userId: this.userId,
      metadata: {
        browser: navigator.userAgent,
        os: navigator.platform,
        url: window.location.href,
        userAgent: navigator.userAgent,
      },
      breadcrumbs: this.logs.slice(-10),
    };

    this.errorQueue.push(report);

    if (import.meta.env.DEV) {
      console.error('[ERROR REPORT]', report);
    }
  }

  public async flush(): Promise<void> {
    if (this.logs.length === 0 && this.performanceMetrics.length === 0 && this.errorQueue.length === 0) {
      return;
    }

    const payload = {
      logs: [...this.logs],
      metrics: [...this.performanceMetrics],
      errors: [...this.errorQueue],
      sessionId: this.sessionId,
      userId: this.userId,
    };

    this.logs = [];
    this.performanceMetrics = [];
    this.errorQueue = [];

    try {
      if (import.meta.env.PROD && navigator.onLine) {
        await fetch(`${this.apiEndpoint}/monitoring/events`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload),
          keepalive: true,
        });
      }
    } catch {
      this.logs = [...payload.logs, ...this.logs];
      this.performanceMetrics = [...payload.metrics, ...this.performanceMetrics];
      this.errorQueue = [...payload.errors, ...this.errorQueue];
    }
  }

  public getSessionId(): string {
    return this.sessionId;
  }

  public getMetrics(): { logs: LogEntry[]; metrics: PerformanceMetric[] } {
    return {
      logs: [...this.logs],
      metrics: [...this.performanceMetrics],
    };
  }

  public destroy(): void {
    if (this.flushTimer) {
      clearInterval(this.flushTimer);
    }
    this.flush();
  }
}

export const monitoring = MonitoringService.getInstance();

export const logger = {
  debug: (message: string, context?: Record<string, unknown>) => monitoring.debug(message, context),
  info: (message: string, context?: Record<string, unknown>) => monitoring.info(message, context),
  warn: (message: string, context?: Record<string, unknown>) => monitoring.warn(message, context),
  error: (message: string, context?: Record<string, unknown>) => monitoring.error(message, context),
  critical: (message: string, context?: Record<string, unknown>) => monitoring.critical(message, context),
};

export const metrics = {
  record: (name: string, value: number, unit: PerformanceMetric['unit'] = 'ms') => {
    const metric = MonitoringService.getInstance();
    metric.info(`[METRIC] ${name}: ${value}${unit}`);
  },
};

export default monitoring;
