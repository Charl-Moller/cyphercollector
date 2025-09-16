import { Component, OnInit, AfterViewInit, ElementRef } from '@angular/core';
import { CommonModule } from '@angular/common';

declare const SwaggerUIBundle: any;

@Component({
  selector: 'app-swagger-ui',
  standalone: true,
  imports: [CommonModule],
  template: `
    <div class="swagger-container">
      <div id="swagger-ui"></div>
    </div>
  `,
  styles: [`
    .swagger-container {
      width: 100%;
      height: 100vh;
      overflow: auto;
    }
    #swagger-ui {
      width: 100%;
      min-height: 100vh;
    }
  `]
})
export class SwaggerUIComponent implements OnInit, AfterViewInit {

  constructor(private elementRef: ElementRef) {}

  ngOnInit() {
    // Load Swagger UI CSS and JS
    this.loadSwaggerAssets();
  }

  ngAfterViewInit() {
    // Initialize Swagger UI after view is ready
    setTimeout(() => {
      this.initializeSwaggerUI();
    }, 100);
  }

  private loadSwaggerAssets() {
    // Load Swagger UI CSS
    const cssLink = document.createElement('link');
    cssLink.rel = 'stylesheet';
    cssLink.href = '/node_modules/swagger-ui-dist/swagger-ui.css';
    document.head.appendChild(cssLink);

    // Load Swagger UI JS Bundle
    const scriptElement = document.createElement('script');
    scriptElement.src = '/node_modules/swagger-ui-dist/swagger-ui-bundle.js';
    scriptElement.onload = () => {
      this.initializeSwaggerUI();
    };
    document.head.appendChild(scriptElement);
  }

  private initializeSwaggerUI() {
    if (typeof SwaggerUIBundle !== 'undefined') {
      SwaggerUIBundle({
        url: '/api/swagger.json', // URL to your API documentation
        dom_id: '#swagger-ui',
        deepLinking: true,
        presets: [
          SwaggerUIBundle.presets.apis,
          SwaggerUIBundle.presets.standalone
        ],
        plugins: [
          SwaggerUIBundle.plugins.DownloadUrl
        ],
        layout: "StandaloneLayout",
        validatorUrl: null,
        tryItOutEnabled: true,
        supportedSubmitMethods: ['get', 'post', 'put', 'delete', 'patch'],
        docExpansion: 'list',
        jsonEditor: false,
        defaultModelRendering: 'schema',
        showRequestHeaders: true,
        showOperationIds: false
      });
    }
  }
}