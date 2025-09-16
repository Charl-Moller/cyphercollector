import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router } from '@angular/router';
import { NgbModule } from '@ng-bootstrap/ng-bootstrap';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [CommonModule, FormsModule, NgbModule],
  template: `
    <div class="container mt-5">
      <div class="row justify-content-center">
        <div class="col-md-6">
          <div class="card">
            <div class="card-header">
              <h3 class="text-center">CypherCollector Login</h3>
            </div>
            <div class="card-body">
              <form (ngSubmit)="onLogin()" #loginForm="ngForm">
                <div class="mb-3">
                  <label for="username" class="form-label">Username</label>
                  <input
                    type="text"
                    class="form-control"
                    id="username"
                    name="username"
                    [(ngModel)]="username"
                    required>
                </div>
                <div class="mb-3">
                  <label for="password" class="form-label">Password</label>
                  <input
                    type="password"
                    class="form-control"
                    id="password"
                    name="password"
                    [(ngModel)]="password"
                    required>
                </div>
                <div class="d-grid">
                  <button
                    type="submit"
                    class="btn btn-primary"
                    [disabled]="!loginForm.form.valid || isLoading">
                    <span *ngIf="isLoading" class="spinner-border spinner-border-sm me-2"></span>
                    Sign In
                  </button>
                </div>
              </form>
              <div *ngIf="error" class="alert alert-danger mt-3">
                {{ error }}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  `,
  styles: [`
    .container {
      min-height: 100vh;
      display: flex;
      align-items: center;
    }
    .card {
      box-shadow: 0 4px 8px rgba(0,0,0,0.1);
      border: none;
      border-radius: 10px;
    }
    .card-header {
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
      color: white;
      border-radius: 10px 10px 0 0 !important;
    }
  `]
})
export class LoginComponent {
  username: string = '';
  password: string = '';
  isLoading: boolean = false;
  error: string = '';

  constructor(private router: Router) {}

  onLogin() {
    if (this.username && this.password) {
      this.isLoading = true;
      this.error = '';

      // Simple authentication - in real app, call authentication service
      setTimeout(() => {
        if (this.username === 'admin' && this.password === 'admin') {
          localStorage.setItem('authenticated', 'true');
          this.router.navigate(['/home']);
        } else {
          this.error = 'Invalid credentials';
        }
        this.isLoading = false;
      }, 1000);
    }
  }
}