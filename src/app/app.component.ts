import { Component } from '@angular/core';
import { RouterOutlet } from '@angular/router';
import { CommonModule } from '@angular/common';

@Component({
  selector: 'snmpcol-app',
  standalone: true,
  imports: [RouterOutlet, CommonModule],
  template: `
    <div class="wrapper">
      <div id="wrapper">
        <router-outlet></router-outlet>
      </div>
    </div>
  `,
  styles: [`
    .wrapper {
      width: 100%;
      height: 100%;
    }
    #wrapper {
      width: 100%;
      height: 100vh;
    }
  `]
})
export class AppComponent {
  title = 'CypherCollector';
}