import { Component, ViewChild, ElementRef, AfterViewChecked, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router, RouterModule } from '@angular/router';
import { HttpClient } from '@angular/common/http';
import { Observable, BehaviorSubject } from 'rxjs';
import { NgbModal, NgbModule } from '@ng-bootstrap/ng-bootstrap';

interface ChatMessage {
  id?: string;
  sender: string;
  text: string;
  timestamp: Date;
  metadata?: any;
  sessionId?: string;
  error?: boolean;
}

interface ChatSession {
  id: string;
  title: string;
  lastMessage: Date;
  messageCount: number;
  userId: string;
}

@Component({
  selector: 'app-home',
  standalone: true,
  imports: [CommonModule, FormsModule, NgbModule, RouterModule],
  template: `
    <div class="container-fluid h-100">
      <div class="row h-100">
        <!-- Sidebar -->
        <div class="col-md-3 bg-light border-end p-3" [class.d-none]="sidebarCollapsed">
          <h5>CypherCollector</h5>
          <div class="mt-4">
            <h6>AI Assistant</h6>
            <div class="card">
              <div class="card-body">
                <div><strong>Provider:</strong> {{ aiDetails.provider }}</div>
                <div><strong>Model:</strong> {{ aiDetails.model }}</div>
                <div><strong>Tools:</strong> {{ aiDetails.tools_loaded }}</div>
                <button class="btn btn-sm btn-secondary mt-2" (click)="refreshAIStatus()">
                  Refresh Status
                </button>
              </div>
            </div>
          </div>

          <div class="mt-4">
            <h6>Chat Sessions</h6>
            <button class="btn btn-primary btn-sm mb-2" (click)="createNewSession()">
              New Session
            </button>
            <div class="list-group">
              <div *ngFor="let session of sessions; trackBy: trackBySessionId"
                   class="list-group-item list-group-item-action"
                   [class.active]="session.id === currentSessionId"
                   (click)="loadSession(session)">
                <div class="d-flex justify-content-between align-items-start">
                  <div class="text-truncate">{{ session.title }}</div>
                  <button class="btn btn-sm btn-outline-danger"
                          (click)="deleteSession(session, $event)">
                    ×
                  </button>
                </div>
              </div>
            </div>
            <div *ngIf="sessions.length === 0" class="text-muted text-center mt-3">
              No sessions yet
            </div>
          </div>

          <div class="mt-4">
            <h6>Navigation</h6>
            <div class="list-group">
              <a routerLink="/docs" class="list-group-item list-group-item-action">API Documentation</a>
            </div>
          </div>
        </div>

        <!-- Main Chat Area -->
        <div class="col-md-9 d-flex flex-column h-100">
          <!-- Header -->
          <div class="border-bottom p-3">
            <div class="d-flex justify-content-between align-items-center">
              <div class="d-flex align-items-center">
                <button class="btn btn-outline-secondary me-2"
                        (click)="toggleSidebar()"
                        [class.d-md-none]="!sidebarCollapsed">
                  ☰
                </button>
                <h5 class="mb-0">{{ sessionTitle }}</h5>
              </div>
              <div>
                <button class="btn btn-outline-secondary btn-sm" (click)="createNewSession()">
                  Clear Chat
                </button>
              </div>
            </div>
          </div>

          <!-- Messages -->
          <div class="flex-grow-1 overflow-auto p-3" #chatContainer>
            <div *ngFor="let message of messages" class="mb-3">
              <div class="d-flex" [ngClass]="{'justify-content-end': message.sender === 'user'}">
                <div class="card" [ngClass]="{
                  'bg-primary text-white': message.sender === 'user',
                  'bg-light': message.sender === 'assistant',
                  'bg-danger text-white': message.error
                }" style="max-width: 80%;">
                  <div class="card-body">
                    <div [innerHTML]="message.sender === 'assistant' ? formatMarkdown(message.text) : message.text"></div>
                    <small class="opacity-75">
                      {{ message.timestamp | date:'medium' }}
                    </small>
                  </div>
                </div>
              </div>
            </div>

            <!-- Loading indicator -->
            <div *ngIf="isLoading" class="d-flex justify-content-start">
              <div class="card bg-light">
                <div class="card-body">
                  <div class="spinner-border spinner-border-sm me-2"></div>
                  AI is thinking...
                </div>
              </div>
            </div>
          </div>

          <!-- Input Area -->
          <div class="border-top p-3">
            <div class="input-group">
              <textarea
                #messageInput
                class="form-control"
                [(ngModel)]="newMessage"
                (keydown)="onKeyPress($event)"
                placeholder="Type your message..."
                rows="2"
                [disabled]="isLoading"></textarea>
              <button class="btn btn-primary"
                      (click)="sendMessage()"
                      [disabled]="!newMessage.trim() || isLoading">
                <span *ngIf="isLoading" class="spinner-border spinner-border-sm me-1"></span>
                Send
              </button>
            </div>
            <div *ngIf="error" class="alert alert-danger mt-2 mb-0">
              {{ error }}
            </div>
          </div>
        </div>
      </div>
    </div>
  `,
  styles: [`
    .container-fluid {
      height: 100vh;
    }
    .overflow-auto {
      scrollbar-width: thin;
    }
    .card {
      border-radius: 12px;
    }
    .bg-primary .card-body {
      padding: 0.75rem;
    }
    .text-truncate {
      max-width: 180px;
    }
    textarea {
      resize: vertical;
    }
    /* Custom table styles for markdown */
    ::ng-deep table {
      border-collapse: collapse;
      width: 100%;
      margin: 15px 0;
      font-size: 14px;
    }
    ::ng-deep th, ::ng-deep td {
      border: 1px solid #ddd;
      padding: 8px 12px;
      text-align: left;
    }
    ::ng-deep th {
      background-color: #f8f9fa;
      font-weight: 600;
    }
    ::ng-deep tr:nth-child(even) {
      background-color: #f9f9f9;
    }
  `]
})
export class HomeComponent implements AfterViewChecked {
  @ViewChild('chatContainer', { static: false }) chatContainer!: ElementRef;
  @ViewChild('messageInput', { static: false }) messageInput!: ElementRef;

  private http = inject(HttpClient);
  private router = inject(Router);
  private modalService = inject(NgbModal);

  // Chat related properties
  messages: ChatMessage[] = [];
  newMessage: string = '';
  isLoading: boolean = false;
  error: string | null = null;
  sessions: ChatSession[] = [];
  currentSessionId: string = '';
  sessionTitle: string = 'New Session';

  // UI state
  sidebarCollapsed: boolean = false;
  isMobile: boolean = false;

  // Observable subjects
  private messagesSubject = new BehaviorSubject<ChatMessage[]>([]);
  public messages$ = this.messagesSubject.asObservable();

  // AI status
  aiDetails: any = {
    provider: 'Azure OpenAI',
    model: 'GPT-4',
    tools_loaded: 18,
    azure_endpoint: true
  };

  constructor() {
    this.checkIfMobile();
    this.loadSessions();
    this.createNewSession();
    this.refreshAIStatus();
  }

  ngAfterViewChecked() {
    this.scrollToBottom();
  }

  checkIfMobile() {
    this.isMobile = window.innerWidth < 768;
  }

  toggleSidebar() {
    this.sidebarCollapsed = !this.sidebarCollapsed;
  }

  createNewSession() {
    this.currentSessionId = this.generateId();
    this.sessionTitle = 'New Session';
    this.messages = [];
    this.messagesSubject.next(this.messages);
  }

  loadSessions() {
    const savedSessions = localStorage.getItem('chat-sessions');
    if (savedSessions) {
      this.sessions = JSON.parse(savedSessions);
    }
  }

  loadSession(session: ChatSession) {
    this.currentSessionId = session.id;
    this.sessionTitle = session.title;
    this.loadMessagesForSession(session.id);
  }

  loadMessagesForSession(sessionId: string) {
    const savedMessages = localStorage.getItem(`chat-messages-${sessionId}`);
    if (savedMessages) {
      this.messages = JSON.parse(savedMessages);
      this.messagesSubject.next(this.messages);
    }
  }

  sendMessage() {
    if (!this.newMessage.trim() || this.isLoading) return;

    const userMessage: ChatMessage = {
      id: this.generateId(),
      sender: 'user',
      text: this.newMessage.trim(),
      timestamp: new Date(),
      sessionId: this.currentSessionId
    };

    this.messages.push(userMessage);
    this.messagesSubject.next(this.messages);
    this.saveMessages();

    const messageText = this.newMessage;
    this.newMessage = '';
    this.isLoading = true;
    this.error = null;

    this.sendToAIAgent(messageText).subscribe({
      next: (response: any) => {
        const botMessage: ChatMessage = {
          id: this.generateId(),
          sender: 'assistant',
          text: response.message || response.answer || 'No response',
          timestamp: new Date(),
          sessionId: this.currentSessionId,
          metadata: response.metadata
        };

        this.messages.push(botMessage);
        this.messagesSubject.next(this.messages);
        this.saveMessages();
        this.updateSessionTitle();
        this.isLoading = false;
      },
      error: (error) => {
        console.error('AI Agent Error:', error);
        const errorMessage: ChatMessage = {
          id: this.generateId(),
          sender: 'system',
          text: 'Sorry, I encountered an error. Please try again.',
          timestamp: new Date(),
          sessionId: this.currentSessionId,
          error: true
        };

        this.messages.push(errorMessage);
        this.messagesSubject.next(this.messages);
        this.isLoading = false;
        this.error = 'Failed to get response from AI agent';
      }
    });
  }

  sendToAIAgent(message: string): Observable<any> {
    const payload = {
      message: message,
      session_id: this.currentSessionId,
      timestamp: new Date().toISOString()
    };

    return this.http.post('/api/ai/chat', payload);
  }

  formatMarkdown(text: string): string {
    if (!text) return '';

    let formatted = text
      .replace(/^---+\s*$/gm, '<hr style="border: none; border-top: 2px solid #ddd; margin: 15px 0; width: 100%;">')
      .replace(/^###\s+(.*?)$/gm, '<h3 style="margin: 15px 0 10px 0; color: #333; font-size: 16px; font-weight: bold; border-bottom: 1px solid #eee; padding-bottom: 5px;">$1</h3>')
      .replace(/^##\s+(.*?)$/gm, '<h2 style="margin: 20px 0 15px 0; color: #333; font-size: 18px; font-weight: bold; border-bottom: 2px solid #ddd; padding-bottom: 8px;">$1</h2>')
      .replace(/^#\s+(.*?)$/gm, '<h1 style="margin: 20px 0 15px 0; color: #333; font-size: 20px; font-weight: bold; border-bottom: 2px solid #333; padding-bottom: 10px;">$1</h1>')
      .replace(/\*\*((?:(?!\*\*).)+)\*\*/g, '<strong style="font-weight: bold; color: #2c3e50;">$1</strong>')
      .replace(/\*([^*\n]+)\*/g, '<em style="font-style: italic; color: #555;">$1</em>')
      .replace(/\`([^\`\n]+)\`/g, '<code style="background: #f4f4f4; padding: 2px 6px; border-radius: 4px; font-family: Monaco, Consolas, monospace; font-size: 13px; color: #d73502;">$1</code>')
      .replace(/^(\|[^\n]+\|)\s*\n\|[\s:|-]*\|\s*\n((?:\|[^\n]+\|\s*\n?)*)/gm, (match, header, rows) => {
        const headerCells = header.split('|').slice(1, -1).map((cell: string) => cell.trim());
        const rowsData = rows.trim().split('\n').map((row: string) =>
          row.split('|').slice(1, -1).map((cell: string) => cell.trim())
        );

        let table = '<table class="table table-striped table-bordered">';
        table += '<thead><tr>';
        headerCells.forEach((cell: string) => {
          table += '<th>' + cell + '</th>';
        });
        table += '</tr></thead><tbody>';

        rowsData.forEach((row: string[]) => {
          table += '<tr>';
          row.forEach((cell: string) => {
            table += '<td>' + cell + '</td>';
          });
          table += '</tr>';
        });

        table += '</tbody></table>';
        return table;
      })
      .replace(/^(\d+)\.\s+(.*)$/gm, '<div style="margin: 2px 0; padding-left: 10px;"><strong style="color: #007cba;">$1.</strong> $2</div>')
      .replace(/^[\s]*[-*•]\s+(.*)$/gm, '<li style="margin: 1px 0; padding-left: 8px; list-style: none; position: relative;">$1</li>');

    return formatted;
  }

  refreshAIStatus() {
    this.http.get('/api/ai/status').subscribe({
      next: (status: any) => {
        this.aiDetails = status;
      },
      error: (error) => {
        console.error('Failed to refresh AI status:', error);
      }
    });
  }

  trackBySessionId(index: number, session: ChatSession): string {
    return session.id;
  }

  deleteSession(session: ChatSession, event: Event) {
    event.stopPropagation();
    this.sessions = this.sessions.filter(s => s.id !== session.id);
    localStorage.removeItem(`chat-messages-${session.id}`);
    localStorage.setItem('chat-sessions', JSON.stringify(this.sessions));

    if (session.id === this.currentSessionId) {
      this.createNewSession();
    }
  }

  onKeyPress(event: KeyboardEvent) {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      this.sendMessage();
    }
  }

  private scrollToBottom() {
    if (this.chatContainer) {
      try {
        this.chatContainer.nativeElement.scrollTop = this.chatContainer.nativeElement.scrollHeight;
      } catch (err) {
        console.warn('Could not scroll to bottom:', err);
      }
    }
  }

  private generateId(): string {
    return Date.now().toString(36) + Math.random().toString(36).substr(2, 9);
  }

  private saveMessages() {
    localStorage.setItem(`chat-messages-${this.currentSessionId}`, JSON.stringify(this.messages));
    this.updateSessionsStorage();
  }

  private updateSessionTitle() {
    if (this.messages.length === 2) {
      const firstUserMessage = this.messages.find(m => m.sender === 'user');
      if (firstUserMessage) {
        this.sessionTitle = firstUserMessage.text.substring(0, 50) + (firstUserMessage.text.length > 50 ? '...' : '');
        this.updateSessionsStorage();
      }
    }
  }

  private updateSessionsStorage() {
    const existingSessionIndex = this.sessions.findIndex(s => s.id === this.currentSessionId);
    const session: ChatSession = {
      id: this.currentSessionId,
      title: this.sessionTitle,
      lastMessage: new Date(),
      messageCount: this.messages.length,
      userId: 'default'
    };

    if (existingSessionIndex >= 0) {
      this.sessions[existingSessionIndex] = session;
    } else {
      this.sessions.unshift(session);
    }

    localStorage.setItem('chat-sessions', JSON.stringify(this.sessions));
  }
}