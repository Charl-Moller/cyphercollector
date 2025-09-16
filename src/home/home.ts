import { Component, ViewChild,ViewContainerRef, ElementRef, AfterViewChecked } from '@angular/core';
import { NgSwitch, NgSwitchCase, NgSwitchDefault } from '@angular/common';
import { Router } from '@angular/router';
import { HttpService } from '../core/http.service';
import { Observable } from 'rxjs/Observable';
import { BlockUIService } from '../common/blockui/blockui-service';
import { BlockUIComponent } from '../common/blockui/blockui-component'; // error
import { ImportFileModal } from '../common/dataservice/import-file-modal';
import { ExportFileModal } from '../common/dataservice/export-file-modal';
import { HomeService } from './home.service';
import { AboutModal } from './about-modal'
import { WindowRef } from '../common/windowref';
declare var _:any;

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
  messages: ChatMessage[];
}

@Component({
  selector: 'home',
  templateUrl: './home.html',
  styleUrls: [ './home.css' ],
  providers: [BlockUIService, HomeService]
})

export class Home implements AfterViewChecked {

  @ViewChild('blocker', { read: ViewContainerRef }) container: ViewContainerRef;
  @ViewChild('importFileModal') public importFileModal : ImportFileModal;
  @ViewChild('exportBulkFileModal') public exportBulkFileModal : ExportFileModal;
  @ViewChild('aboutModal') public aboutModal : AboutModal;
  @ViewChild('RuntimeComponent') public rt : any;
  @ViewChild('chatContainer') public chatContainer : ElementRef;
  @ViewChild('messageTextarea') public messageTextarea : ElementRef;
  nativeWindow: any
  response: string;
  api: string;
  item_type: string;
  version: RInfo;
  configurationItems : Array<any> = [
  {'title': 'Variable Catalog', 'selector' : 'varcatalog'},
  {'title': 'Influx Servers', 'selector' : 'influxserver'},
  {'title': 'OID Conditions', 'selector' : 'oidcondition'},
  {'title': 'SNMP Metrics', 'selector' : 'snmpmetric'},
  {'title': 'Measurements', 'selector' : 'measurement'},
  {'title': 'Measurement Groups', 'selector' : 'measgroup'},
  {'title': 'Measurement Filters', 'selector' : 'measfilter'},
  {'title': 'Custom Filters', 'selector' : 'customfilter'},
  {'title': 'SNMP Devices', 'selector' : 'snmpdevice'},
  ];

  runtimeItems : Array<any> = [
  {'title': 'Device status', 'selector' : 'runtime'},
  ];

  mode : boolean = false;
  userIn : boolean = false;

  elapsedReload: string = '';
  lastReload: Date;

  // AI Assistant properties
  chatMessages: ChatMessage[] = [];
  currentMessage: string = '';
  isLoading: boolean = false;
  aiConnected: boolean = false;
  aiStatus: string = 'Checking...';
  aiDetails: any = {};
  sessionId: string = '';
  
  // Chat History properties
  chatSessions: ChatSession[] = [];
  currentChatSessionId: string = '';
  currentChatMessages: ChatMessage[] = [];
  showChatHistory: boolean = false;
  currentUserId: string = '';
  private shouldScrollToBottom: boolean = false;

  constructor(private winRef: WindowRef,public router: Router, public httpAPI: HttpService, private _blocker: BlockUIService, public homeService: HomeService) {
    this.nativeWindow = winRef.nativeWindow;
    this.getFooterInfo();
    this.item_type= "runtime";
    this.initializeUserId();
    this.loadChatHistory();
    this.checkAIStatus();
  }
  
  ngAfterViewChecked(): void {
    if (this.shouldScrollToBottom) {
      this.scrollToBottom();
      this.shouldScrollToBottom = false;
    }
    this.adjustTextareaHeight();
  }

  link(url: string) {
    this.nativeWindow.open(url);
  }


  logout() {
    this.homeService.userLogout()
    .subscribe(
    response => {
      this.router.navigate(['/sign-in']);
    },
    error => {
      alert(error.text());
      console.log(error.text());
    }
    );
  }
  changeModeMenu() {
    this.mode = !this.mode
  }

  clickMenu(selected : string) : void {
    this.item_type = "";
    this.item_type = selected;
  }

  showImportModal() {
    this.importFileModal.initImport();
  }

  showExportBulkModal() {
    this.exportBulkFileModal.initExportModal(null, false);
  }

  showAboutModal() {
    this.aboutModal.showModal(this.version);
  }

  showAIAssistant() {
    this.item_type = "ai-assistant";
  }

  reloadConfig() {
    this._blocker.start(this.container, "Reloading Conf. Please wait...");
    if (this.rt) this.rt.updateRuntimeInfo(null,null,false);
    this.homeService.reloadConfig()
    .subscribe(
    response => {
      this.lastReload = new Date();
      this.elapsedReload = response;
      this._blocker.stop();
    },
    error => {
      this._blocker.stop();
      alert(error.text());
      console.log(error.text());
    }
    );
  }

  getFooterInfo() {
    this.homeService.getInfo()
    .subscribe(data => {
      this.version = data;
      this.userIn = true;
    },
    err => console.error(err),
    () =>  {}
    );
  }

  // AI Assistant methods
  checkAIStatus() {
    this.httpAPI.get('/api/ai/openai/health')
      .map(response => response.json())
      .subscribe(
        data => {
          console.log('AI Status response:', data);
          this.aiDetails = data;
          this.aiConnected = data.agent_ready && data.status === 'healthy';
          this.aiStatus = this.aiConnected ? 'Ready' : 'Not Ready';
          if (this.aiConnected && this.chatMessages.length === 0) {
            console.log('Adding welcome message, current session ID:', this.sessionId);
            this.addWelcomeMessage();
          }
        },
        error => {
          console.error('AI Status check failed:', error);
          this.aiConnected = false;
          this.aiStatus = 'Connection Failed';
          this.aiDetails = {};
        }
      );
  }

  addWelcomeMessage() {
    const welcomeMsg = `Hello! I'm your AI Network Assistant powered by Azure OpenAI. I can help you with:

• 📊 **SNMP Monitoring**: Analyze device configurations and suggest improvements
• 🔍 **Network Discovery**: Discover and configure new network devices  
• 🛠️ **Troubleshooting**: Diagnose monitoring issues and connectivity problems
• 💡 **OID Recommendations**: Get the best OIDs for monitoring your devices
• 📈 **Performance Optimization**: Optimize your monitoring setup

I have access to ${this.aiDetails.tools_loaded || 0} specialized SNMP tools. Ask me anything about your network monitoring setup!`;

    const welcomeMessage: ChatMessage = {
      id: this.generateMessageId(),
      sender: 'ai',
      text: welcomeMsg,
      timestamp: new Date()
    };
    
    this.currentChatMessages.push(welcomeMessage);
    this.chatMessages = [...this.currentChatMessages];
    this.shouldScrollToBottom = true;
  }

  sendMessage() {
    if (!this.currentMessage.trim() || this.isLoading || !this.aiConnected) {
      return;
    }

    // Ensure we have a current chat session
    if (!this.currentChatSessionId) {
      this.createNewChat();
    }

    // Add user message
    const userMessage: ChatMessage = {
      id: this.generateMessageId(),
      sender: 'user',
      text: this.currentMessage,
      timestamp: new Date()
    };
    
    this.currentChatMessages.push(userMessage);
    this.chatMessages = [...this.currentChatMessages];

    const messageText = this.currentMessage;
    this.currentMessage = '';
    this.isLoading = true;
    this.shouldScrollToBottom = true;

    // Send to AI with session context
    const requestBody = {
      message: messageText,
      session_id: this.sessionId || undefined
    };
    
    console.log('Sending chat request:', requestBody);
    console.log('Current session ID:', this.sessionId);
    
    this.httpAPI.post('/api/ai/openai/chat', requestBody)
      .map(response => response.json())
      .subscribe(
        data => {
          this.isLoading = false;
          console.log('Chat response received:', data);
          
          // Store session ID for context continuity
          if (data.session_id) {
            this.sessionId = data.session_id;
            console.log('Session ID updated to:', this.sessionId);
          }
          
          const aiMessage: ChatMessage = {
            id: this.generateMessageId(),
            sender: 'ai',
            text: data.response,
            timestamp: new Date(),
            metadata: data.metadata,
            sessionId: data.session_id
          };
          
          this.currentChatMessages.push(aiMessage);
          this.chatMessages = [...this.currentChatMessages];
          this.shouldScrollToBottom = true;
          this.saveChatSession();
        },
        error => {
          this.isLoading = false;
          const errorMessage: ChatMessage = {
            id: this.generateMessageId(),
            sender: 'ai',
            text: 'Sorry, I encountered an error processing your request. Please try again.',
            timestamp: new Date(),
            error: true
          };
          
          this.currentChatMessages.push(errorMessage);
          this.chatMessages = [...this.currentChatMessages];
          console.error('AI Chat error:', error);
          this.shouldScrollToBottom = true;
          this.saveChatSession();
        }
      );
  }

  quickMessage(message: string) {
    this.currentMessage = message;
    this.sendMessage();
  }

  formatMessage(text: string): string {
    if (!text) return '';
    
    // Convert markdown-like formatting to HTML
    let formatted = text
      // First handle horizontal rules before other processing
      .replace(/^---+\s*$/gm, '<hr style="border: none; border-top: 2px solid #ddd; margin: 15px 0; width: 100%;">')
      
      // Headers - more flexible matching
      .replace(/^###\s+(.*?)$/gm, '<h3 style="margin: 15px 0 10px 0; color: #333; font-size: 16px; font-weight: bold; border-bottom: 1px solid #eee; padding-bottom: 5px;">$1</h3>')
      .replace(/^##\s+(.*?)$/gm, '<h2 style="margin: 20px 0 15px 0; color: #333; font-size: 18px; font-weight: bold; border-bottom: 2px solid #ddd; padding-bottom: 8px;">$1</h2>')
      .replace(/^#\s+(.*?)$/gm, '<h1 style="margin: 20px 0 15px 0; color: #333; font-size: 20px; font-weight: bold; border-bottom: 2px solid #333; padding-bottom: 10px;">$1</h1>')
      
      // Bold and italic (non-greedy matching)
      .replace(/\*\*((?:(?!\*\*).)+)\*\*/g, '<strong style="font-weight: bold; color: #2c3e50;">$1</strong>')
      .replace(/\*([^*\n]+)\*/g, '<em style="font-style: italic; color: #555;">$1</em>')
      
      // Code blocks and inline code
      .replace(/`([^`\n]+)`/g, '<code style="background: #f4f4f4; padding: 2px 6px; border-radius: 4px; font-family: Monaco, Consolas, monospace; font-size: 13px; color: #d73502;">$1</code>')

      // Tables - handle markdown tables with better formatting
      .replace(/^(\|[^\n]+\|)\s*\n\|[\s:|-]*\|\s*\n((?:\|[^\n]+\|\s*\n?)*)/gm, function(match, header, rows) {
        const headerCells = header.split('|').slice(1, -1).map(cell => cell.trim());
        const rowsData = rows.trim().split('\n').map(row =>
          row.split('|').slice(1, -1).map(cell => cell.trim())
        );

        let table = '<div style="overflow-x: auto; margin: 15px 0;"><table style="border-collapse: collapse; width: 100%; min-width: 600px; font-family: -apple-system, BlinkMacSystemFont, \'Segoe UI\', Roboto, sans-serif; font-size: 14px; box-shadow: 0 1px 3px rgba(0,0,0,0.2);">';
        table += '<thead><tr>';
        headerCells.forEach(cell => {
          table += '<th style="border: 1px solid #d1d5db; padding: 12px 16px; text-align: left; font-weight: 600; background: linear-gradient(to bottom, #f9fafb, #f3f4f6); color: #374151; white-space: nowrap;">' + cell + '</th>';
        });
        table += '</tr></thead><tbody>';

        rowsData.forEach((row, index) => {
          const bgColor = index % 2 === 0 ? '#ffffff' : '#f9fafb';
          table += '<tr style="background-color: ' + bgColor + '; transition: background-color 0.15s ease;">';
          row.forEach(cell => {
            table += '<td style="border: 1px solid #e5e7eb; padding: 10px 16px; vertical-align: top; color: #1f2937; white-space: nowrap;">' + cell + '</td>';
          });
          table += '</tr>';
        });

        table += '</tbody></table></div>';
        return table;
      })
      
      // Numbered lists (before bullet points)
      .replace(/^(\d+)\.\s+(.*)$/gm, '<div class="numbered-item" style="margin: 2px 0; padding-left: 10px;"><strong style="color: #007cba;">$1.</strong> $2</div>')

      // Bullet points
      .replace(/^[\s]*[-*•]\s+(.*)$/gm, '<li class="bullet-item" style="margin: 1px 0; padding-left: 8px; list-style: none; position: relative;">$1</li>');
    
    // Wrap bullet points in proper ul tags with custom bullets
    formatted = formatted.replace(/(<li class="bullet-item"[^>]*>[\s\S]*?<\/li>)/g, function(match) {
      return '<ul style="margin: 5px 0; padding-left: 20px;">' +
             match.replace(/<li class="bullet-item"/g, '<li style="margin: 1px 0; position: relative;" class="bullet-item"') +
             '</ul>';
    });

    // Clean up multiple consecutive ul tags
    formatted = formatted.replace(/<\/ul>\s*<ul[^>]*>/g, '');

    // Add custom bullet points with CSS
    formatted = formatted.replace(/<li style="margin: 1px 0; position: relative;" class="bullet-item">/g,
      '<li style="margin: 1px 0; position: relative; padding-left: 15px;" class="bullet-item">');
    
    // Wrap content in paragraph if no block elements present
    if (!formatted.includes('<h') && !formatted.includes('<ul') && !formatted.includes('<div') && !formatted.includes('<hr')) {
      formatted = '<p style="margin: 10px 0; line-height: 1.5;">' + formatted + '</p>';
    } else if (!formatted.startsWith('<')) {
      // If it starts with text, wrap the beginning in a paragraph
      const firstBlockMatch = formatted.match(/<(h\d|ul|div|hr)/);
      if (firstBlockMatch) {
        const splitIndex = formatted.indexOf(firstBlockMatch[0]);
        const beforeBlock = formatted.substring(0, splitIndex).trim();
        const afterBlock = formatted.substring(splitIndex);
        if (beforeBlock) {
          formatted = '<p style="margin: 10px 0; line-height: 1.5;">' + beforeBlock + '</p>' + afterBlock;
        }
      }
    }
    
    return formatted;
  }

  scrollToBottom() {
    setTimeout(() => {
      if (this.chatContainer && this.chatContainer.nativeElement) {
        const container = this.chatContainer.nativeElement;
        container.scrollTop = container.scrollHeight;
      }
    }, 100);
  }

  refreshAIStatus() {
    this.checkAIStatus();
  }

  clearChat() {
    this.currentChatMessages = [];
    this.chatMessages = [];
    this.sessionId = ''; // Reset session for new conversation
    if (this.aiConnected) {
      this.addWelcomeMessage();
    }
    this.saveChatSession();
  }
  
  // Chat History Management
  initializeUserId() {
    // Get user ID from session/local storage or generate one
    this.currentUserId = localStorage.getItem('snmp_collector_user_id') || this.generateUserId();
    localStorage.setItem('snmp_collector_user_id', this.currentUserId);
  }
  
  generateUserId(): string {
    return 'user_' + Math.random().toString(36).substr(2, 9) + '_' + Date.now();
  }
  
  generateMessageId(): string {
    return 'msg_' + Math.random().toString(36).substr(2, 9) + '_' + Date.now();
  }
  
  generateSessionId(): string {
    return 'session_' + Math.random().toString(36).substr(2, 9) + '_' + Date.now();
  }
  
  loadChatHistory() {
    const historyKey = `snmp_chat_history_${this.currentUserId}`;
    const savedHistory = localStorage.getItem(historyKey);
    
    if (savedHistory) {
      try {
        this.chatSessions = JSON.parse(savedHistory).map((session: any) => ({
          ...session,
          lastMessage: new Date(session.lastMessage),
          messages: session.messages.map((msg: any) => ({
            ...msg,
            timestamp: new Date(msg.timestamp)
          }))
        }));
        
        // Sort sessions by last message date (newest first)
        this.chatSessions.sort((a, b) => b.lastMessage.getTime() - a.lastMessage.getTime());
        
        // Load the most recent session if available
        if (this.chatSessions.length > 0 && !this.currentChatSessionId) {
          this.loadChatSession(this.chatSessions[0].id);
        }
      } catch (error) {
        console.error('Error loading chat history:', error);
        this.chatSessions = [];
      }
    }
  }
  
  saveChatHistory() {
    const historyKey = `snmp_chat_history_${this.currentUserId}`;
    try {
      localStorage.setItem(historyKey, JSON.stringify(this.chatSessions));
    } catch (error) {
      console.error('Error saving chat history:', error);
    }
  }
  
  createNewChat() {
    const newSessionId = this.generateSessionId();
    const newSession: ChatSession = {
      id: newSessionId,
      title: 'New Chat',
      lastMessage: new Date(),
      messageCount: 0,
      userId: this.currentUserId,
      messages: []
    };
    
    this.chatSessions.unshift(newSession);
    this.currentChatSessionId = newSessionId;
    this.currentChatMessages = [];
    this.chatMessages = [];
    this.sessionId = '';
    
    if (this.aiConnected) {
      this.addWelcomeMessage();
    }
    
    this.saveChatHistory();
  }
  
  loadChatSession(sessionId: string) {
    const session = this.chatSessions.find(s => s.id === sessionId);
    if (session) {
      this.currentChatSessionId = sessionId;
      this.currentChatMessages = [...session.messages];
      this.chatMessages = [...session.messages];
      this.shouldScrollToBottom = true;
    }
  }
  
  saveChatSession() {
    if (!this.currentChatSessionId) return;
    
    const session = this.chatSessions.find(s => s.id === this.currentChatSessionId);
    if (session) {
      session.messages = [...this.currentChatMessages];
      session.messageCount = session.messages.length;
      session.lastMessage = new Date();
      
      // Update title based on first user message
      const firstUserMessage = session.messages.find(m => m.sender === 'user');
      if (firstUserMessage && session.title === 'New Chat') {
        session.title = firstUserMessage.text.substring(0, 50) + (firstUserMessage.text.length > 50 ? '...' : '');
      }
      
      this.saveChatHistory();
    }
  }
  
  // Textarea auto-resize functionality
  onTextareaKeyDown(event: KeyboardEvent) {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      this.sendMessage();
    } else {
      // Trigger height adjustment after the content changes
      setTimeout(() => this.adjustTextareaHeight(), 0);
    }
  }
  
  adjustTextareaHeight() {
    if (this.messageTextarea && this.messageTextarea.nativeElement) {
      const textarea = this.messageTextarea.nativeElement;
      textarea.style.height = 'auto';
      
      // Calculate new height based on scroll height, with min/max limits
      const minHeight = 38; // Minimum height (1 row)
      const maxHeight = 200; // Maximum height (~10 rows)
      const newHeight = Math.min(Math.max(textarea.scrollHeight, minHeight), maxHeight);
      
      textarea.style.height = newHeight + 'px';
      
      // Handle scrolling if content exceeds max height
      if (textarea.scrollHeight > maxHeight) {
        textarea.style.overflowY = 'scroll';
      } else {
        textarea.style.overflowY = 'hidden';
      }
    }
  }
  
  // Track by functions for ngFor performance
  trackBySessionId(index: number, session: ChatSession): string {
    return session.id;
  }
  
  trackByMessageId(index: number, message: ChatMessage): string {
    return message.id || index.toString();
  }
}
