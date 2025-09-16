import { Routes } from '@angular/router';
import { HomeComponent } from '../home/home.component';
import { LoginComponent } from '../login/login.component';
import { SwaggerUIComponent } from '../swagger-ui/swagger-ui.component';

export const routes: Routes = [
  { path: '', redirectTo: '/home', pathMatch: 'full' },
  { path: 'home', component: HomeComponent },
  { path: 'sign-in', component: LoginComponent },
  { path: 'docs', component: SwaggerUIComponent },
];
